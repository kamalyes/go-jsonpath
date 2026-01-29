/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 20:15:33
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 20:15:33
 * @FilePath: \go-jsonpath\function_bench_test.go
 * @Description: 函数模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

// BenchmarkGetLength 测试 length() 函数性能
func BenchmarkGetLength(b *testing.B) {
	tests := []struct {
		name string
		obj  any
	}{
		{"小数组", []any{1, 2, 3, 5, 6}},
		{"大数组", make([]any, 1000)},
		{"字符串", "hello world"},
		{"Map", map[string]any{"a": 1, "b": 2, "c": 3}},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = getLength(tt.obj)
			}
		})
	}
}

// BenchmarkEvalCount 测试 count() 函数性能
func BenchmarkEvalCount(b *testing.B) {
	obj := map[string]any{
		"items": make([]any, 100),
	}
	root := []any{obj}
	args := []string{"@.items"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = evalCount(obj, root, args)
	}
}

// BenchmarkEvalMatch 测试 match() 函数性能
func BenchmarkEvalMatch(b *testing.B) {
	obj := map[string]any{
		"name": "REES",
	}
	args := []string{"@.name", "REES"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = evalMatch(obj, obj, args)
	}
}

// BenchmarkEvalSearch 测试 search() 函数性能
func BenchmarkEvalSearch(b *testing.B) {
	obj := map[string]any{
		"name": "John REES Smith",
	}
	args := []string{"@.name", "REES"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = evalSearch(obj, obj, args)
	}
}
