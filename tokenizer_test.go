/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:30:05
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:30:05
 * @FilePath: \go-jsonpath\tokenizer_test.go
 * @Description: 词法分析器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTokenize 测试 JSONPath 表达式分词
func TestTokenize(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    []string
		wantErr bool
	}{
		{"根节点", "$", []string{"$"}, false},
		{"当前节点", "@", []string{"@"}, false},
		{"简单路径", "$.store.book", []string{"$", "store", "book"}, false},
		{"数组索引", "$.store.book[0]", []string{"$", "store", "book[0]"}, false},
		{"数组切片", "$.store.book[0:3]", []string{"$", "store", "book[0:3]"}, false},
		{"递归搜索", "$..author", []string{"$", "..", "author"}, false},
		{"通配符", "$.store.*", []string{"$", "store", "*"}, false},
		{"递归+通配符", "$..*", []string{"$", ".."}, false},
		{"过滤器", "$.store.book[?(@.price < 10)]", []string{"$", "store", "book[?(@.price < 10)]"}, false},
		{"函数调用", "$.store.book.length()", []string{"$", "store", "book", "length()"}, false},
		{"引号字符串", `$.store."book name"`, []string{"$", "store", "book name"}, false},
		{"多个索引", "$.store.book[0,1,2]", []string{"$", "store", "book[0,1,2]"}, false},
		{"缺少开头", "store.book", nil, true}, // 应该报错
		{"空字符串", "", nil, true},           // 空字符串也应该报错
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tokenize(tt.query)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestTokenizeEdgeCases 测试边界情况
func TestTokenizeEdgeCases(t *testing.T) {
	// 未闭合的引号
	result, err := tokenize(`$.store."unclosed`)
	assert.NoError(t, err)
	assert.Contains(t, result[len(result)-1], `"`)

	// 转义的右括号
	result, err = tokenize(`$.store[test\]]`)
	assert.NoError(t, err)
	assert.Contains(t, result[len(result)-1], `\]`)

	// 连续的点
	result, err = tokenize("$...test")
	assert.NoError(t, err)
	assert.Contains(t, result, "..")
}
