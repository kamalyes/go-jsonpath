/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:35:28
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:35:28
 * @FilePath: \go-jsonpath\parser_test.go
 * @Description: Token 解析器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseToken 测试 token 解析
func TestParseToken(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		wantOp    string
		wantKey   string
		checkArgs bool // 是否检查 args 不为 nil
		wantErr   bool
	}{
		{"根节点$", "$", opRoot, "$", false, false},
		{"通配符*", "*", opScan, "*", false, false},
		{"递归..", "..", opRecursive, "..", false, false},
		{"简单键", "store", opKey, "store", false, false},
		{"函数调用", "length()", opFunc, "length", false, false},
		{"数组索引", "book[0]", opIdx, "book", true, false},
		{"数组切片", "book[0:3]", opRange, "book", true, false},
		{"数组通配符", "book[*]", opRange, "book", true, false},
		{"过滤器", "book[?(@.price < 10)]", opFilter, "book", true, false},
		{"多个索引", "book[0,1,2]", opIdx, "book", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, key, args, err := parseToken(tt.token)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantOp, op)
				assert.Equal(t, tt.wantKey, key)
				if tt.checkArgs {
					assert.NotNil(t, args)
				}
			}
		})
	}
}

// TestParseIndexToken 测试索引解析
func TestParseIndexToken(t *testing.T) {
	op, key, args, err := parseToken("book[0,1,2]")
	assert.NoError(t, err)
	assert.Equal(t, opIdx, op)
	assert.Equal(t, "book", key)
	assert.Equal(t, []int{0, 1, 2}, args)

	// 无效索引
	_, _, _, err = parseToken("book[abc]")
	assert.Error(t, err)
}

// TestParseRangeToken 测试范围解析
func TestParseRangeToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  [2]any
	}{
		{"完整范围", "book[0:3]", [2]any{0, 3}},
		{"省略开始", "book[:3]", [2]any{nil, 3}},
		{"省略结束", "book[2:]", [2]any{2, nil}},
		{"全部省略", "book[:]", [2]any{nil, nil}},
		{"通配符", "book[*]", [2]any{nil, nil}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, key, args, err := parseToken(tt.token)
			assert.NoError(t, err)
			assert.Equal(t, opRange, op)
			assert.Equal(t, "book", key)
			assert.Equal(t, tt.want, args)
		})
	}
}

// TestParseFilterToken 测试过滤器解析
func TestParseFilterToken(t *testing.T) {
	tests := []struct {
		name   string
		token  string
		wantOp string
	}{
		{"简单过滤", "book[?(@.price < 10)]", opFilter},
		{"存在性检查", "book[?(@.isbn)]", opFilter},
		{"正则匹配", "book[?(@.author =~ /REES/)]", opFilter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, _, args, err := parseToken(tt.token)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantOp, op)
			assert.NotEmpty(t, args)
		})
	}
}

// TestParseTokenErrors 测试解析错误
func TestParseTokenErrors(t *testing.T) {
	// 括号太短
	_, _, _, err := parseToken("book[]")
	assert.Error(t, err)

	// 多个范围
	_, _, _, err = parseToken("book[0:1:2]")
	assert.Error(t, err)
}
