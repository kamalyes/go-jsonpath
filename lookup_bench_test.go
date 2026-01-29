/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 20:05:13
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 20:05:13
 * @FilePath: \go-jsonpath\lookup_bench_test.go
 * @Description: 查询执行器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

// BenchmarkLookup 测试查询性能
func BenchmarkLookup(b *testing.B) {
	data := createBookstoreData()

	tests := []struct {
		name string
		path string
	}{
		{"简单路径", "$.store.book[0].title"},
		{"数组切片", "$.store.book[0:2].price"},
		{"数组通配符", "$.store.book[*].author"},
		{"过滤器", "$.store.book[?(@.price < 10)]"},
		{"递归搜索", "$..price"},
		{"复杂路径", "$..book[?(@.price < 10)].title"},
		{"函数调用", "$.store.book.length()"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			c, _ := Compile(tt.path)
			
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = c.Lookup(data)
			}
		})
	}
}

// BenchmarkLookupParallel 测试并发查询性能
func BenchmarkLookupParallel(b *testing.B) {
	data := createBookstoreData()
	c, _ := Compile("$.store.book[*].price")

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			benchResult, benchError = c.Lookup(data)
		}
	})
}

// BenchmarkLookupDataSize 测试不同数据规模的查询性能
func BenchmarkLookupDataSize(b *testing.B) {
	sizes := []int{10, 100, 1000}

	for _, size := range sizes {
		b.Run(formatSize(size), func(b *testing.B) {
			data := createDataWithSize(size)
			c, _ := Compile("$[*].value")
			
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = c.Lookup(data)
			}
		})
	}
}

// 辅助函数：创建指定大小的测试数据
func createDataWithSize(size int) []any {
	data := make([]any, size)
	for i := 0; i < size; i++ {
		data[i] = map[string]any{
			"id":    i,
			"value": i * 10,
			"name":  "item",
		}
	}
	return data
}

// 辅助函数：格式化大小
func formatSize(size int) string {
	if size >= 1000 {
		return "1k"
	}
	return string(rune('0' + size/10))
}
