/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:50:08
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:50:08
 * @FilePath: \go-jsonpath\accessor_bench_test.go
 * @Description: 数据访问器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

var benchResult any

// BenchmarkGetKey 测试键值获取性能
func BenchmarkGetKey(b *testing.B) {
	data := map[string]any{
		"name":  "张三",
		"age":   30,
		"email": "test@example.com",
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = getKey(data, "name")
	}
}

// BenchmarkGetKeyFromSlice 测试从 Slice 获取键值性能
func BenchmarkGetKeyFromSlice(b *testing.B) {
	data := []any{
		map[string]any{"name": "A", "value": 1},
		map[string]any{"name": "B", "value": 2},
		map[string]any{"name": "C", "value": 3},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = getKey(data, "name")
	}
}

// BenchmarkGetIdx 测试数组索引性能
func BenchmarkGetIdx(b *testing.B) {
	arr := []any{1, 2, 3, 5, 6, 7, 8, 9, 10}

	tests := []struct {
		name string
		idx  int
	}{
		{"正索引", 0},
		{"中间索引", 5},
		{"负索引", -1},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = getIdx(arr, tt.idx)
			}
		})
	}
}

// BenchmarkGetRange 测试数组切片性能
func BenchmarkGetRange(b *testing.B) {
	arr := make([]any, 100)
	for i := range arr {
		arr[i] = i
	}

	tests := []struct {
		name string
		from any
		to   any
	}{
		{"前10个", 0, 10},
		{"中间10个", 50, 60},
		{"最后10个", -10, nil},
		{"全部", nil, nil},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = getRange(arr, tt.from, tt.to)
			}
		})
	}
}

// BenchmarkGetAllDescendants 测试递归获取后代节点性能
func BenchmarkGetAllDescendants(b *testing.B) {
	data := map[string]any{
		"a": 1,
		"b": map[string]any{
			"c": 2,
			"d": map[string]any{
				"e": 3,
				"f": 5,
			},
		},
		"g": []any{6, 7, 8},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult = getAllDescendants(data)
	}
}
