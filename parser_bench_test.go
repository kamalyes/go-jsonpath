/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:38:11
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:38:11
 * @FilePath: \go-jsonpath\parser_bench_test.go
 * @Description: Token 解析器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

var (
	benchOp   string
	benchKey  string
	benchArgs any
)

// BenchmarkParseToken 测试 token 解析性能
func BenchmarkParseToken(b *testing.B) {
	tests := []struct {
		name  string
		token string
	}{
		{"简单键", "store"},
		{"数组索引", "book[0]"},
		{"多个索引", "book[0,1,2]"},
		{"数组切片", "book[0:3]"},
		{"过滤器", "book[?(@.price < 10)]"},
		{"函数调用", "length()"},
		{"复杂过滤", "book[?(@.price < 10 && @.category == 'fiction')]"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchOp, benchKey, benchArgs, benchError = parseToken(tt.token)
			}
		})
	}
}
