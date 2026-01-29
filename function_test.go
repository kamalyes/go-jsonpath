/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:50:11
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:50:11
 * @FilePath: \go-jsonpath\function_test.go
 * @Description: 函数模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGetLength 测试 length() 函数
func TestGetLength(t *testing.T) {
	tests := []struct {
		name    string
		obj     any
		want    any
		wantErr bool
	}{
		{"数组长度", []any{1, 2, 3, 5, 6}, 5, false},
		{"字符串长度", "hello", 5, false},
		{"Map长度", map[string]any{"a": 1, "b": 2}, 2, false},
		{"空数组", []any{}, 0, false},
		{"空字符串", "", 0, false},
		{"nil", nil, nil, false},
		{"不支持的类型", 123, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getLength(tt.obj)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestEvalFunc 测试函数调用
func TestEvalFunc(t *testing.T) {
	arr := []any{1, 2, 3}

	result, err := evalFunc(arr, "length")
	assert.NoError(t, err)
	assert.Equal(t, 3, result)

	// 不支持的函数
	_, err = evalFunc(arr, "unknown")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported function")
}

// TestEvalCount 测试 count() 函数
func TestEvalCount(t *testing.T) {
	obj := map[string]any{
		"items": []any{1, 2, 3},
	}
	root := []any{obj}

	tests := []struct {
		name    string
		args    []string
		want    any
		wantErr bool
	}{
		{"统计数组", []string{"@.items"}, 3, false},
		{"统计根数组", []string{"@"}, 1, false},
		{"空数组", []string{"@.empty"}, 0, false},
		{"字符串长度", []string{"hello"}, 5, false},
		{"参数错误", []string{}, nil, true},
		{"参数过多", []string{"a", "b"}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evalCount(obj, root, tt.args)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestEvalMatch 测试 match() 函数
func TestEvalMatch(t *testing.T) {
	obj := map[string]any{
		"name": "REES",
	}

	tests := []struct {
		name    string
		args    []string
		want    bool
		wantErr bool
	}{
		{"完全匹配", []string{"@.name", "REES"}, true, false},
		{"不匹配", []string{"@.name", "SMITH"}, false, false},
		{"正则匹配", []string{"@.name", "R.*S"}, true, false},
		{"参数错误", []string{"@.name"}, false, true},
		{"无效正则", []string{"@.name", "["}, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evalMatch(obj, obj, tt.args)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestEvalSearch 测试 search() 函数
func TestEvalSearch(t *testing.T) {
	obj := map[string]any{
		"name": "John REES Smith",
	}

	tests := []struct {
		name    string
		args    []string
		want    bool
		wantErr bool
	}{
		{"部分匹配", []string{"@.name", "REES"}, true, false},
		{"不匹配", []string{"@.name", "JONES"}, false, false},
		{"正则搜索", []string{"@.name", "R.*S"}, true, false},
		{"参数错误", []string{"@.name"}, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evalSearch(obj, obj, tt.args)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestParseFunctionArgs 测试函数参数解析
func TestParseFunctionArgs(t *testing.T) {
	tests := []struct {
		name string
		args string
		want []string
	}{
		{"单个参数", "@.name", []string{"@.name"}},
		{"两个参数", "@.name, 'REES'", []string{"@.name", "'REES'"}},
		{"嵌套括号", "count(@.items), 0", []string{"count(@.items)", "0"}},
		{"空参数", "", nil},    // 空字符串应该返回 nil 或空切片
		{"空格参数", "  ", nil}, // 只有空格也应该返回 nil
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseFunctionArgs(tt.args)
			if tt.want == nil {
				assert.Empty(t, result)
			} else {
				assert.Equal(t, tt.want, result)
			}
		})
	}
}
