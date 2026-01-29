/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:05:22
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:05:22
 * @FilePath: \go-jsonpath\filter_test.go
 * @Description: 过滤器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseFilter 测试过滤表达式解析
func TestParseFilter(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		wantLp string
		wantOp string
		wantRp string
	}{
		{"存在性检查", "@.isbn", "@.isbn", "exists", ""},
		{"小于比较", "@.price < 10", "@.price", "<", "10"},
		{"小于等于", "@.price <= 10", "@.price", "<=", "10"},
		{"等于", "@.type == '多云'", "@.type", "==", "'多云'"},
		{"大于", "@.price > 10", "@.price", ">", "10"},
		{"大于等于", "@.price >= 10", "@.price", ">=", "10"},
		{"正则匹配", "@.author =~ /.*REES/", "@.author", "=~", "/.*REES/"},
		{"函数调用", "count(@.items) > 0", "count(@.items)", ">", "0"},
		{"引号内空格", "@.name == 'John Smith'", "@.name", "==", "'John Smith'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lp, op, rp, err := parseFilter(tt.filter)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantLp, lp)
			assert.Equal(t, tt.wantOp, op)
			assert.Equal(t, tt.wantRp, rp)
		})
	}
}

// TestGetFiltered 测试过滤功能
func TestGetFiltered(t *testing.T) {
	books := []any{
		map[string]any{"title": "Go编程", "price": 50.0, "isbn": "123"},
		map[string]any{"title": "Python编程", "price": 60.0},
		map[string]any{"title": "Java编程", "price": 30.0, "isbn": "456"},
	}

	// 价格小于 55
	result, err := getFiltered(books, books, "@.price < 55")
	assert.NoError(t, err)
	assert.Len(t, result, 2)

	// 存在 isbn 字段
	result, err = getFiltered(books, books, "@.isbn")
	assert.NoError(t, err)
	assert.Len(t, result, 2)

	// 价格等于 60
	result, err = getFiltered(books, books, "@.price == 60")
	assert.NoError(t, err)
	assert.Len(t, result, 1)
}

// TestRegFilterCompile 测试正则表达式编译
func TestRegFilterCompile(t *testing.T) {
	// 有效正则
	re, err := regFilterCompile("/test/")
	assert.NoError(t, err)
	assert.NotNil(t, re)

	// 无效格式
	_, err = regFilterCompile("test")
	assert.Error(t, err)

	// 空规则
	_, err = regFilterCompile("//")
	assert.Error(t, err)
}

// TestEvalRegFilter 测试正则过滤
func TestEvalRegFilter(t *testing.T) {
	obj := map[string]any{"author": "REES"}
	pat := regexp.MustCompile(".*REES.*")

	result, err := evalRegFilter(obj, obj, "@.author", pat)
	assert.NoError(t, err)
	assert.True(t, result)

	// nil pattern
	_, err = evalRegFilter(obj, obj, "@.author", nil)
	assert.Error(t, err)

	// 非字符串类型
	obj2 := map[string]any{"value": 123}
	_, err = evalRegFilter(obj2, obj2, "@.value", pat)
	assert.Error(t, err)
}

// TestEvalFilter 测试过滤条件评估
func TestEvalFilter(t *testing.T) {
	obj := map[string]any{
		"price": 50.0,
		"name":  "Go编程",
	}

	tests := []struct {
		name    string
		lp      string
		op      string
		rp      string
		want    bool
		wantErr bool
	}{
		{"小于", "@.price", "<", "60", true, false},
		{"大于", "@.price", ">", "30", true, false},
		{"等于", "@.price", "==", "50", true, false},
		{"存在性", "@.price", "exists", "", true, false},
		{"字符串比较", "@.name", "==", "Go编程", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evalFilter(obj, obj, tt.lp, tt.op, tt.rp)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestFilterGetFromExplicitPath 测试从显式路径获取值
func TestFilterGetFromExplicitPath(t *testing.T) {
	obj := map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"price": 50.0},
			},
		},
	}

	result, err := filterGetFromExplicitPath(obj, "@.store.book[0].price")
	assert.NoError(t, err)
	assert.Equal(t, 50.0, result)

	// 无效路径
	_, err = filterGetFromExplicitPath(obj, "store.book")
	assert.Error(t, err)
}

// TestGetFilteredWithMap 测试 Map 过滤
func TestGetFilteredWithMap(t *testing.T) {
	data := map[string]any{
		"book1": map[string]any{"price": 50.0},
		"book2": map[string]any{"price": 60.0},
		"book3": map[string]any{"price": 30.0},
	}

	result, err := getFiltered(data, data, "@.price < 55")
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

// TestEvalFilterFunc 测试过滤器中的函数调用
func TestEvalFilterFunc(t *testing.T) {
	obj := map[string]any{
		"items": []any{1, 2, 3},
	}

	// count() 函数
	result, err := evalFilterFunc(obj, obj, "count(@.items)")
	assert.NoError(t, err)
	assert.Equal(t, 3, result)

	// 无效函数
	_, err = evalFilterFunc(obj, obj, "unknown()")
	assert.Error(t, err)

	// 括号不匹配
	_, err = evalFilterFunc(obj, obj, "count(@.items")
	assert.Error(t, err)
}

// TestGetLpValue 测试获取左操作数值
func TestGetLpValue(t *testing.T) {
	obj := map[string]any{
		"price": 50.0,
		"items": []any{1, 2, 3},
	}

	// 普通路径
	result, err := getLpValue(obj, obj, "@.price")
	assert.NoError(t, err)
	assert.Equal(t, 50.0, result)

	// 函数调用
	result, err = getLpValue(obj, obj, "count(@.items)")
	assert.NoError(t, err)
	assert.Equal(t, 3, result)

	// 字面量
	result, err = getLpValue(obj, obj, "literal")
	assert.NoError(t, err)
	assert.Equal(t, "literal", result)
}
