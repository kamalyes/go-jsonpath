/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:05:17
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:05:17
 * @FilePath: \go-jsonpath\compile_test.go
 * @Description: 编译器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompile 测试 JSONPath 表达式编译
func TestCompile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
		errMsg  string
	}{
		{"根节点$", "$.store.book", false, ""},
		{"当前节点@", "@.price", false, ""},
		{"空路径", "", true, "empty path"},
		{"缺少根节点", "store.book", true, "should start with '$' or '@'"},
		{"递归搜索", "$..author", false, ""},
		{"数组索引", "$.store.book[0]", false, ""},
		{"数组切片", "$.store.book[0:3]", false, ""},
		{"过滤器", "$.store.book[?(@.price < 10)]", false, ""},
		{"函数调用", "$.store.book.length()", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiled, err := Compile(tt.path)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				assert.Nil(t, compiled)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, compiled)
				assert.Equal(t, tt.path, compiled.path)
			}
		})
	}
}

// TestMustCompile 测试 MustCompile panic 行为
func TestMustCompile(t *testing.T) {
	assert.NotPanics(t, func() {
		c := MustCompile("$.store.book")
		assert.NotNil(t, c)
	})

	assert.Panics(t, func() {
		MustCompile("")
	})
}

// TestJsonPathLookup 测试便捷函数
func TestJsonPathLookup(t *testing.T) {
	data := map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"title": "Go编程", "price": 50.0},
				map[string]any{"title": "Python编程", "price": 60.0},
			},
		},
	}

	result, err := JsonPathLookup(data, "$.store.book[0].title")
	assert.NoError(t, err)
	assert.Equal(t, "Go编程", result)

	result, err = JsonPathLookup(data, "")
	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestCompiledString 测试 String 方法
func TestCompiledString(t *testing.T) {
	c, err := Compile("$.store.book")
	require.NoError(t, err)

	str := c.String()
	assert.Contains(t, str, "Compiled lookup")
	assert.Contains(t, str, "$.store.book")
}
