/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:10:37
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:10:37
 * @FilePath: \go-jsonpath\lookup_test.go
 * @Description: 查询执行器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 测试数据
func createBookstoreData() map[string]any {
	return map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{
					"category": "reference",
					"author":   "Nigel Rees",
					"title":    "Sayings of the Century",
					"price":    8.95,
				},
				map[string]any{
					"category": "fiction",
					"author":   "Evelyn Waugh",
					"title":    "Sword of Honour",
					"price":    12.99,
				},
				map[string]any{
					"category": "fiction",
					"author":   "Herman Melville",
					"title":    "Moby Dick",
					"isbn":     "0-553-21311-3",
					"price":    8.99,
				},
			},
			"bicycle": map[string]any{
				"color": "red",
				"price": 19.95,
			},
		},
	}
}

// TestLookupBasicPath 测试基本路径查询
func TestLookupBasicPath(t *testing.T) {
	data := createBookstoreData()

	tests := []struct {
		name string
		path string
		want any
	}{
		{"根节点", "$", data},
		{"单层路径", "$.store", data["store"]},
		{"多层路径", "$.store.bicycle.color", "red"},
		{"数组第一个元素", "$.store.book[0].title", "Sayings of the Century"},
		{"数组最后一个元素", "$.store.book[-1].title", "Moby Dick"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.path)
			require.NoError(t, err)

			result, err := c.Lookup(data)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, result)
		})
	}
}

// TestLookupArrayOperations 测试数组操作
func TestLookupArrayOperations(t *testing.T) {
	data := createBookstoreData()

	// 数组切片
	c, err := Compile("$.store.book[0:2].title")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	assert.Equal(t, []any{"Sayings of the Century", "Sword of Honour"}, result)

	// 多个索引
	c, err = Compile("$.store.book[0,2].title")
	require.NoError(t, err)
	result, err = c.Lookup(data)
	assert.NoError(t, err)
	assert.Equal(t, []any{"Sayings of the Century", "Moby Dick"}, result)

	// 通配符
	c, err = Compile("$.store.book[*].author")
	require.NoError(t, err)
	result, err = c.Lookup(data)
	assert.NoError(t, err)
	assert.Len(t, result, 3)
}

// TestLookupRecursiveDescent 测试递归搜索
func TestLookupRecursiveDescent(t *testing.T) {
	data := createBookstoreData()

	// 递归获取所有 price
	c, err := Compile("$..price")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	prices := result.([]any)
	assert.Len(t, prices, 4) // 3本书 + 1辆自行车
}

// TestLookupFilter 测试过滤器
func TestLookupFilter(t *testing.T) {
	data := createBookstoreData()

	tests := []struct {
		name    string
		path    string
		wantLen int
	}{
		{"价格小于10", "$.store.book[?(@.price < 10)]", 2},
		{"价格大于等于10", "$.store.book[?(@.price >= 10)]", 1},
		{"价格等于8.95", "$.store.book[?(@.price == 8.95)]", 1},
		{"价格不等于8.95", "$.store.book[?(@.price != 8.95)]", 2},
		{"存在isbn", "$.store.book[?(@.isbn)]", 1},
		{"不存在isbn", "$.store.book[?(!@.isbn)]", 2}, // 取反：不存在 isbn 的书有2本
		{"category等于fiction", "$.store.book[?(@.category == 'fiction')]", 2},
		{"category等于reference", "$.store.book[?(@.category == 'reference')]", 1},
		{"author包含Melville", "$.store.book[?(@.author == 'Herman Melville')]", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.path)
			require.NoError(t, err)

			result, err := c.Lookup(data)
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

// TestLookupFilterWithExtraction 测试过滤器 + 字段提取
func TestLookupFilterWithExtraction(t *testing.T) {
	data := createBookstoreData()

	// 过滤后提取 title
	c, err := Compile("$.store.book[?(@.price < 10)].title")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	titles := result.([]any)
	assert.Len(t, titles, 2)
	assert.Contains(t, titles, "Sayings of the Century")
	assert.Contains(t, titles, "Moby Dick")

	// 过滤后提取 author
	c, err = Compile("$.store.book[?(@.category == 'fiction')].author")
	require.NoError(t, err)
	result, err = c.Lookup(data)
	assert.NoError(t, err)
	authors := result.([]any)
	assert.Len(t, authors, 2)
	assert.Contains(t, authors, "Evelyn Waugh")
	assert.Contains(t, authors, "Herman Melville")
}

// TestLookupFilterComparison 测试各种比较操作符
func TestLookupFilterComparison(t *testing.T) {
	data := createBookstoreData()

	tests := []struct {
		name       string
		path       string
		wantLen    int
		checkFirst func(t *testing.T, item any)
	}{
		{
			"小于<",
			"$.store.book[?(@.price < 10)]",
			2,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.Less(t, book["price"].(float64), 10.0)
			},
		},
		{
			"小于等于<=",
			"$.store.book[?(@.price <= 8.95)]",
			1,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.LessOrEqual(t, book["price"].(float64), 8.95)
			},
		},
		{
			"等于==",
			"$.store.book[?(@.price == 12.99)]",
			1,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.Equal(t, 12.99, book["price"].(float64))
			},
		},
		{
			"大于等于>=",
			"$.store.book[?(@.price >= 12.99)]",
			1,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.GreaterOrEqual(t, book["price"].(float64), 12.99)
			},
		},
		{
			"大于>",
			"$.store.book[?(@.price > 10)]",
			1,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.Greater(t, book["price"].(float64), 10.0)
			},
		},
		{
			"不等于!=",
			"$.store.book[?(@.price != 8.95)]",
			2,
			func(t *testing.T, item any) {
				book := item.(map[string]any)
				assert.NotEqual(t, 8.95, book["price"].(float64))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.path)
			require.NoError(t, err)

			result, err := c.Lookup(data)
			assert.NoError(t, err)

			books := result.([]any)
			assert.Len(t, books, tt.wantLen)

			if tt.wantLen > 0 && tt.checkFirst != nil {
				tt.checkFirst(t, books[0])
			}
		})
	}
}

// TestLookupFilterStringComparison 测试字符串比较
func TestLookupFilterStringComparison(t *testing.T) {
	data := createBookstoreData()

	tests := []struct {
		name    string
		path    string
		wantLen int
	}{
		{"字符串相等-单引号", "$.store.book[?(@.category == 'fiction')]", 2},
		{"字符串相等-双引号", `$.store.book[?(@.category == "fiction")]`, 2},
		{"字符串不等", "$.store.book[?(@.category != 'fiction')]", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.path)
			require.NoError(t, err)

			result, err := c.Lookup(data)
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

// TestLookupFunction 测试函数调用
func TestLookupFunction(t *testing.T) {
	data := createBookstoreData()

	// 数组长度
	c, err := Compile("$.store.book.length()")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	assert.Equal(t, 3, result)
}

// TestLookupErrors 测试错误情况
func TestLookupErrors(t *testing.T) {
	data := createBookstoreData()

	tests := []struct {
		name string
		path string
	}{
		{"不存在的键", "$.store.notexist"},
		{"索引越界", "$.store.book[100]"},
		{"空索引数组", "$.store.book[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.path)
			if err != nil {
				return // 编译错误也是预期的
			}

			_, err = c.Lookup(data)
			assert.Error(t, err)
		})
	}
}

// TestLookupRootArray 测试根节点为数组
func TestLookupRootArray(t *testing.T) {
	data := []any{
		map[string]any{"name": "Alice", "age": 30},
		map[string]any{"name": "Bob", "age": 25},
	}

	// 过滤根数组
	c, err := Compile("$[?(@.age > 26)]")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	assert.Len(t, result, 1)

	// 获取所有 name
	c, err = Compile("$[*].name")
	require.NoError(t, err)
	result, err = c.Lookup(data)
	assert.NoError(t, err)
	assert.Equal(t, []any{"Alice", "Bob"}, result)
}

// TestLookupComplexPath 测试复杂路径
func TestLookupComplexPath(t *testing.T) {
	data := createBookstoreData()

	// 递归 + 过滤 + 字段提取
	c, err := Compile("$..book[?(@.price < 10)].title")
	require.NoError(t, err)
	result, err := c.Lookup(data)
	assert.NoError(t, err)
	titles := result.([]any)
	assert.Len(t, titles, 2)
	assert.Contains(t, titles, "Sayings of the Century")
	assert.Contains(t, titles, "Moby Dick")
}
