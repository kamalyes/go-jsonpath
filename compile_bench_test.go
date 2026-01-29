/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:30:15
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:30:15
 * @FilePath: \go-jsonpath\compile_bench_test.go
 * @Description: 编译器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

var (
	benchCompiled *Compiled
	benchError    error
)

// BenchmarkCompile 测试编译性能
func BenchmarkCompile(b *testing.B) {
	tests := []struct {
		name string
		path string
	}{
		{"简单路径", "$.store.book"},
		{"数组索引", "$.store.book[0]"},
		{"数组切片", "$.store.book[0:3]"},
		{"过滤器", "$.store.book[?(@.price < 10)]"},
		{"递归搜索", "$..author"},
		{"复杂过滤", "$.store.book[?(@.price < 10 && @.category == 'fiction')]"},
		{"函数调用", "$.store.book.length()"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchCompiled, benchError = Compile(tt.path)
			}
		})
	}
}

// BenchmarkMustCompile 测试 MustCompile 性能
func BenchmarkMustCompile(b *testing.B) {
	b.ReportAllocs()
	path := "$.store.book[0].title"
	
	for i := 0; i < b.N; i++ {
		benchCompiled = MustCompile(path)
	}
}

// BenchmarkJsonPathLookup 测试便捷函数性能
func BenchmarkJsonPathLookup(b *testing.B) {
	b.ReportAllocs()
	data := map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"title": "Go编程", "price": 50.0},
			},
		},
	}
	path := "$.store.book[0].title"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = JsonPathLookup(data, path)
	}
}
