// Copyright 2018 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package prom2json

import (
	"math"
	"reflect"
	"testing"

	"github.com/davecgh/go-spew/spew"
	dto "github.com/prometheus/client_model/go"
)

type testCase struct {
	name    string
	mFamily *dto.MetricFamily
	output  *Family
}

var tcs = []testCase{
	testCase{
		name: "test counter",
		mFamily: &dto.MetricFamily{
			Name: strPtr("counter1"),
			Type: metricTypePtr(dto.MetricType_COUNTER),
			Metric: []*dto.Metric{
				// Test metric with tags
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Counter: &dto.Counter{
						Value: floatPtr(1),
					},
				},
				// Test metric with tags and timestamp
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "foo"),
						createLabelPair("tag2", "bar"),
					},
					TimestampMs: int64Ptr(123456),
					Counter: &dto.Counter{
						Value: floatPtr(42),
					},
				},
				// Test metric without tags
				&dto.Metric{
					Label: []*dto.LabelPair{},
					Counter: &dto.Counter{
						Value: floatPtr(2),
					},
				},
				// Test metric with -Inf
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("inf", "neg"),
					},
					Counter: &dto.Counter{
						Value: floatPtr(math.Inf(-1)),
					},
				},
				// Test metric with +Inf
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("inf", "pos"),
					},
					Counter: &dto.Counter{
						Value: floatPtr(math.Inf(1)),
					},
				},
			},
		},
		output: &Family{
			Name: "counter1",
			Help: "",
			Type: "COUNTER",
			Metrics: []any{
				Metric{
					Labels: map[string]string{
						"tag2": "def",
						"tag1": "abc",
					},
					Value: "1",
				},
				Metric{
					Labels: map[string]string{
						"tag2": "bar",
						"tag1": "foo",
					},
					TimestampMs: "123456",
					Value:       "42",
				},
				Metric{
					Labels: map[string]string{},
					Value:  "2",
				},
				Metric{
					Labels: map[string]string{
						"inf": "neg",
					},
					Value: "-Inf",
				},
				Metric{
					Labels: map[string]string{
						"inf": "pos",
					},
					Value: "+Inf",
				},
			},
		},
	},
	testCase{
		name: "test summaries",
		mFamily: &dto.MetricFamily{
			Name: strPtr("summary1"),
			Type: metricTypePtr(dto.MetricType_SUMMARY),
			Metric: []*dto.Metric{
				&dto.Metric{
					// Test summary with NaN
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Summary: &dto.Summary{
						SampleCount: uintPtr(1),
						SampleSum:   floatPtr(2),
						Quantile: []*dto.Quantile{
							createQuantile(0.5, 3),
							createQuantile(0.9, 4),
							createQuantile(0.99, math.NaN()),
						},
					},
				},
			},
		},
		output: &Family{
			Name: "summary1",
			Help: "",
			Type: "SUMMARY",
			Metrics: []any{
				Summary{
					Labels: map[string]string{
						"tag1": "abc",
						"tag2": "def",
					},
					Quantiles: map[string]string{
						"0.5":  "3",
						"0.9":  "4",
						"0.99": "NaN",
					},
					Count: "1",
					Sum:   "2",
				},
			},
		},
	},
	testCase{
		name: "test histograms",
		mFamily: &dto.MetricFamily{
			Name: strPtr("histogram1"),
			Type: metricTypePtr(dto.MetricType_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					// Test summary with NaN
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Histogram: &dto.Histogram{
						SampleCount: uintPtr(1),
						SampleSum:   floatPtr(2),
						Bucket: []*dto.Bucket{
							createBucket(250000, 3),
							createBucket(500000, 4),
							createBucket(1e+06, 5),
						},
					},
				},
			},
		},
		output: &Family{
			Name: "histogram1",
			Help: "",
			Type: "HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
						"tag2": "def",
					},
					Buckets: map[string]string{
						"250000": "3",
						"500000": "4",
						"1e+06":  "5",
					},
					Count: "1",
					Sum:   "2",
				},
			},
		},
	},
	testCase{
		name: "test float histograms",
		mFamily: &dto.MetricFamily{
			Name: strPtr("histogram1"),
			Type: metricTypePtr(dto.MetricType_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					// Test summary with NaN
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Histogram: &dto.Histogram{
						SampleCountFloat: floatPtr(1),
						SampleSum:        floatPtr(2),
						Bucket: []*dto.Bucket{
							createFloatBucket(250000, 3),
							createFloatBucket(500000, 4),
							createFloatBucket(1e+06, 5),
						},
					},
				},
			},
		},
		output: &Family{
			Name: "histogram1",
			Help: "",
			Type: "HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
						"tag2": "def",
					},
					Buckets: map[string]string{
						"250000": "3",
						"500000": "4",
						"1e+06":  "5",
					},
					Count: "1",
					Sum:   "2",
				},
			},
		},
	},
	testCase{
		name: "test native histograms",
		mFamily: &dto.MetricFamily{
			Name: strPtr("histogram2"),
			Type: metricTypePtr(dto.MetricType_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					// Test summary with NaN
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Histogram: &dto.Histogram{
						SampleCount: uintPtr(10),
						SampleSum:   floatPtr(123.45),
						Schema:      int32Ptr(1),
						PositiveSpan: []*dto.BucketSpan{
							createBucketSpan(0, 3),
							createBucketSpan(1, 1),
						},
						PositiveDelta: []int64{1, 2, 3, 4},
					},
				},
			},
		},
		output: &Family{
			Name: "histogram2",
			Help: "",
			Type: "HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
						"tag2": "def",
					},
					Buckets: [][]any{
						{
							uint64(0),
							"0.7071067811865475",
							"1",
							"1",
						},
						{
							uint64(0),
							"1",
							"1.414213562373095",
							"3",
						},
						{
							uint64(0),
							"1.414213562373095",
							"2",
							"6",
						},
						{
							uint64(0),
							"2.82842712474619",
							"4",
							"10",
						},
					},
					Count: "10",
					Sum:   "123.45",
				},
			},
		},
	},
	testCase{
		name: "test native float histograms",
		mFamily: &dto.MetricFamily{
			Name: strPtr("histogram2"),
			Type: metricTypePtr(dto.MetricType_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					// Test summary with NaN
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
						createLabelPair("tag2", "def"),
					},
					Histogram: &dto.Histogram{
						SampleCountFloat: floatPtr(10),
						SampleSum:        floatPtr(123.45),
						Schema:           int32Ptr(1),
						PositiveSpan: []*dto.BucketSpan{
							createBucketSpan(0, 3),
							createBucketSpan(1, 1),
						},
						PositiveCount: []float64{1, 3, 6, 10},
					},
				},
			},
		},
		output: &Family{
			Name: "histogram2",
			Help: "",
			Type: "HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
						"tag2": "def",
					},
					Buckets: [][]any{
						{
							uint64(0),
							"0.7071067811865475",
							"1",
							"1",
						},
						{
							uint64(0),
							"1",
							"1.414213562373095",
							"3",
						},
						{
							uint64(0),
							"1.414213562373095",
							"2",
							"6",
						},
						{
							uint64(0),
							"2.82842712474619",
							"4",
							"10",
						},
					},
					Count: "10",
					Sum:   "123.45",
				},
			},
		},
	},
	testCase{
		name: "test gauge histogram",
		mFamily: &dto.MetricFamily{
			Name: strPtr("gauge_histogram1"),
			Type: metricTypePtr(dto.MetricType_GAUGE_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
					},
					Histogram: &dto.Histogram{
						SampleCount: uintPtr(3),
						SampleSum:   floatPtr(4.5),
						Bucket: []*dto.Bucket{
							createBucket(1.0, 1),
							createBucket(5.0, 3),
						},
					},
				},
			},
		},
		output: &Family{
			Name: "gauge_histogram1",
			Help: "",
			Type: "GAUGE_HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
					},
					Buckets: map[string]string{
						"1": "1",
						"5": "3",
					},
					Count: "3",
					Sum:   "4.5",
				},
			},
		},
	},
	testCase{
		name: "test zero-only native histogram",
		mFamily: &dto.MetricFamily{
			Name: strPtr("histogram_zero_only"),
			Type: metricTypePtr(dto.MetricType_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					Label: []*dto.LabelPair{
						createLabelPair("tag1", "abc"),
					},
					Histogram: &dto.Histogram{
						SampleCount:   uintPtr(5),
						SampleSum:     floatPtr(0),
						Schema:        int32Ptr(1),
						ZeroThreshold: floatPtr(0.001),
						ZeroCount:     uintPtr(5),
					},
				},
			},
		},
		output: &Family{
			Name: "histogram_zero_only",
			Help: "",
			Type: "HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{
						"tag1": "abc",
					},
					Buckets: [][]any{
						{
							uint64(3),
							"-0.001",
							"0.001",
							"5",
						},
					},
					Count: "5",
					Sum:   "0",
				},
			},
		},
	},
	testCase{
		name: "test zero-only native float gauge histogram",
		mFamily: &dto.MetricFamily{
			Name: strPtr("gauge_histogram_zero_float"),
			Type: metricTypePtr(dto.MetricType_GAUGE_HISTOGRAM),
			Metric: []*dto.Metric{
				&dto.Metric{
					Label: []*dto.LabelPair{},
					Histogram: &dto.Histogram{
						SampleCountFloat: floatPtr(5.5),
						SampleSum:        floatPtr(0),
						Schema:           int32Ptr(1),
						ZeroThreshold:    floatPtr(0.001),
						ZeroCountFloat:   floatPtr(5.5),
					},
				},
			},
		},
		output: &Family{
			Name: "gauge_histogram_zero_float",
			Help: "",
			Type: "GAUGE_HISTOGRAM",
			Metrics: []any{
				Histogram{
					Labels: map[string]string{},
					Buckets: [][]any{
						{
							uint64(3),
							"-0.001",
							"0.001",
							"5.5",
						},
					},
					Count: "5.5",
					Sum:   "0",
				},
			},
		},
	},
}

func TestConvertToMetricFamily(t *testing.T) {
	for _, tc := range tcs {
		output := NewFamily(tc.mFamily)
		if !reflect.DeepEqual(tc.output, output) {
			t.Errorf("test case %s: conversion to metricFamily format failed:\nexpected:\n%s\n\nactual:\n%s",
				tc.name, spew.Sdump(tc.output), spew.Sdump(output))
		}
	}
}

func strPtr(s string) *string {
	return &s
}

func floatPtr(f float64) *float64 {
	return &f
}

func metricTypePtr(mt dto.MetricType) *dto.MetricType {
	return &mt
}

func uintPtr(u uint64) *uint64 {
	return &u
}

func int32Ptr(i int32) *int32 {
	return &i
}

func int64Ptr(i int64) *int64 {
	return &i
}

func createLabelPair(name string, value string) *dto.LabelPair {
	return &dto.LabelPair{
		Name:  &name,
		Value: &value,
	}
}

func createQuantile(q float64, v float64) *dto.Quantile {
	return &dto.Quantile{
		Quantile: &q,
		Value:    &v,
	}
}

func createBucket(bound float64, count uint64) *dto.Bucket {
	return &dto.Bucket{
		UpperBound:      &bound,
		CumulativeCount: &count,
	}
}

func createFloatBucket(bound float64, count float64) *dto.Bucket {
	return &dto.Bucket{
		UpperBound:           &bound,
		CumulativeCountFloat: &count,
	}
}

func createBucketSpan(offset int32, length uint32) *dto.BucketSpan {
	return &dto.BucketSpan{
		Offset: &offset,
		Length: &length,
	}
}
