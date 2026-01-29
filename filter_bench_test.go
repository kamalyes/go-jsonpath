/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 20:10:27
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 20:10:27
 * @FilePath: \go-jsonpath\filter_bench_test.go
 * @Description: 过滤器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"regexp"
	"testing"
)

// BenchmarkParseFilter 测试过滤表达式解析性能
func BenchmarkParseFilter(b *testing.B) {
	tests := []struct {
		name   string
		filter string
	}{
		{"简单比较", "@.price < 10"},
		{"等于", "@.type == 'fiction'"},
		{"正则", "@.author =~ /.*REES/"},
		{"函数调用", "count(@.items) > 0"},
		{"复杂表达式", "@.price < 10 && @.category == 'fiction'"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, _, _, benchError = parseFilter(tt.filter)
			}
		})
	}
}

// BenchmarkGetFiltered 测试过滤性能
func BenchmarkGetFiltered(b *testing.B) {
	books := make([]any, 100)
	for i := 0; i < 100; i++ {
		books[i] = map[string]any{
			"title": "Book",
			"price": float64(i),
		}
	}

	tests := []struct {
		name   string
		filter string
	}{
		{"小于", "@.price < 50"},
		{"等于", "@.price == 50"},
		{"大于", "@.price > 50"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = getFiltered(books, books, tt.filter)
			}
		})
	}
}

// BenchmarkEvalRegFilter 测试正则过滤性能
func BenchmarkEvalRegFilter(b *testing.B) {
	obj := map[string]any{"author": "Nigel REES"}
	pat := regexp.MustCompile(".*REES.*")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, benchError = evalRegFilter(obj, obj, "@.author", pat)
	}
}

// BenchmarkEvalFilter 测试过滤条件评估性能
func BenchmarkEvalFilter(b *testing.B) {
	obj := map[string]any{
		"price": 50.0,
		"name":  "Go编程",
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, benchError = evalFilter(obj, obj, "@.price", "<", "60")
	}
}
