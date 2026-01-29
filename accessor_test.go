/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:22:13
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:22:13
 * @FilePath: \go-jsonpath\accessor_test.go
 * @Description: 数据访问器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGetKey 测试从对象获取键值
func TestGetKey(t *testing.T) {
	tests := []struct {
		name    string
		obj     any
		key     string
		want    any
		wantErr bool
	}{
		{"Map获取存在的键", map[string]any{"name": "张三", "age": 30}, "name", "张三", false},
		{"Map获取不存在的键", map[string]any{"name": "张三"}, "age", nil, true},
		{"Slice获取键", []any{map[string]any{"name": "A"}, map[string]any{"name": "B"}}, "name", []any{"A", "B"}, false},
		{"Slice空键返回自身", []any{1, 2, 3}, "", []any{1, 2, 3}, false},
		{"Struct获取字段", struct{ Name string }{"张三"}, "Name", "张三", false},
		{"nil对象", nil, "key", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getKey(tt.obj, tt.key)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestGetIdx 测试数组索引访问
func TestGetIdx(t *testing.T) {
	tests := []struct {
		name    string
		arr     []any
		idx     int
		want    any
		wantErr bool
	}{
		{"正常索引", []any{1, 2, 3}, 0, 1, false},
		{"最后一个元素", []any{1, 2, 3}, 2, 3, false},
		{"负索引-1", []any{1, 2, 3}, -1, 3, false},
		{"负索引-2", []any{1, 2, 3}, -2, 2, false},
		{"索引越界", []any{1, 2, 3}, 5, nil, true},
		{"负索引越界", []any{1, 2, 3}, -5, nil, true},
		{"空数组", []any{}, 0, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getIdx(tt.arr, tt.idx)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestGetRange 测试数组切片
func TestGetRange(t *testing.T) {
	arr := []any{1, 2, 3, 5, 6}

	tests := []struct {
		name    string
		obj     any
		from    any
		to      any
		want    any
		wantErr bool
	}{
		{"正常范围[0:3]", arr, 0, 3, []any{1, 2, 3}, false},
		{"从开始[:3]", arr, nil, 3, []any{1, 2, 3}, false},
		{"到结尾[2:]", arr, 2, nil, []any{3, 5, 6}, false},
		{"全部[:]", arr, nil, nil, arr, false},
		{"负索引[-3:]", arr, -3, nil, []any{3, 5, 6}, false},
		{"负索引到正索引[-3:4]", arr, -3, 4, []any{3, 5}, false},
		{"超出范围自动截断", arr, 0, 100, arr, false},
		{"from越界", arr, 10, 20, nil, true},
		{"Map通配符", map[string]any{"a": 1, "b": 2}, nil, nil, []any{1, 2}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getRange(tt.obj, tt.from, tt.to)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.name == "Map通配符" {
					// Map 的值顺序不确定，只检查长度
					assert.Len(t, result, len(tt.want.([]any)))
				} else {
					assert.Equal(t, tt.want, result)
				}
			}
		})
	}
}

// TestGetAllDescendants 测试递归获取所有后代节点
func TestGetAllDescendants(t *testing.T) {
	data := map[string]any{
		"a": 1,
		"b": map[string]any{
			"c": 2,
			"d": 3,
		},
		"e": []any{5, 6},
	}

	result := getAllDescendants(data)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, data)
	assert.Contains(t, result, 1)
	assert.Contains(t, result, 2)
	assert.Contains(t, result, 3)
	assert.Contains(t, result, 5)
	assert.Contains(t, result, 6)
}

// TestGetKeyFromStruct 测试从结构体获取字段
func TestGetKeyFromStruct(t *testing.T) {
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	person := Person{Name: "张三", Age: 30}

	// 通过字段名获取
	result, err := getKey(person, "Name")
	assert.NoError(t, err)
	assert.Equal(t, "张三", result)

	// 通过 json tag 获取
	result, err = getKey(person, "name")
	assert.NoError(t, err)
	assert.Equal(t, "张三", result)

	// 不存在的字段
	result, err = getKey(person, "NotExist")
	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestGetKeyFromPointer 测试从指针获取值
func TestGetKeyFromPointer(t *testing.T) {
	data := map[string]any{"name": "张三"}
	ptr := &data

	result, err := getKey(ptr, "name")
	assert.NoError(t, err)
	assert.Equal(t, "张三", result)

	// nil 指针
	var nilPtr *map[string]any
	result, err = getKey(nilPtr, "name")
	assert.Error(t, err)
}
