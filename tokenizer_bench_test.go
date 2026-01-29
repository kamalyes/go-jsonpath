/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:35:22
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:35:22
 * @FilePath: \go-jsonpath\tokenizer_bench_test.go
 * @Description: 词法分析器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

var benchTokens []string

// BenchmarkTokenize 测试分词性能
func BenchmarkTokenize(b *testing.B) {
	tests := []struct {
		name  string
		query string
	}{
		{"简单路径", "$.store.book"},
		{"深层路径", "$.store.book[0].author.name"},
		{"数组索引", "$.store.book[0]"},
		{"数组切片", "$.store.book[0:3]"},
		{"过滤器", "$.store.book[?(@.price < 10)]"},
		{"递归搜索", "$..author"},
		{"复杂表达式", "$.store.book[?(@.price < 10 && @.category == 'fiction')].title"},
		{"引号字符串", `$.store."book name"[0]`},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchTokens, benchError = tokenize(tt.query)
			}
		})
	}
}
