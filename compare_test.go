/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 19:15:03
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 19:15:03
 * @FilePath: \go-jsonpath\compare_test.go
 * @Description: 比较运算模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestIsNumber 测试数字类型判断
func TestIsNumber(t *testing.T) {
	tests := []struct {
		name string
		val  any
		want bool
	}{
		{"整数", 123, true},
		{"浮点数", 123.5, true},
		{"数字字符串", "123", true},
		{"浮点字符串", "123.5", true},
		{"非数字字符串", "abc", false},
		{"布尔值", true, false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isNumber(tt.val)
			assert.Equal(t, tt.want, result)
		})
	}
}

// TestCmpAny 测试任意类型比较
func TestCmpAny(t *testing.T) {
	tests := []struct {
		name    string
		obj1    any
		obj2    any
		op      string
		want    bool
		wantErr bool
	}{
		{"数字小于", 5, 10, OpLessThan, true, false},
		{"数字大于", 10, 5, OpGreaterThan, true, false},
		{"数字等于", 10, 10, OpEqual, true, false},
		{"数字不等于", 10, 5, OpNotEqual, true, false},
		{"数字小于等于", 5, 10, OpLessOrEqual, true, false},
		{"数字大于等于", 10, 5, OpGreaterOrEqual, true, false},
		{"lt操作符", 5, 10, OpLt, true, false},
		{"gt操作符", 10, 5, OpGt, true, false},
		{"eq操作符", 10, 10, OpEq, true, false},
		{"ne操作符", 10, 5, OpNe, true, false},
		{"le操作符", 5, 10, OpLe, true, false},
		{"ge操作符", 10, 5, OpGe, true, false},
		{"字符串小于", "a", "b", OpLessThan, true, false},
		{"字符串等于", "test", "test", OpEqual, true, false},
		{"字符串大于", "b", "a", OpGreaterThan, true, false},
		{"混合类型", "10", 5, OpGreaterThan, true, false},
		{"无效操作符", 5, 10, "invalid", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cmpAny(tt.obj1, tt.obj2, tt.op)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

// TestCmpAnyEdgeCases 测试边界情况
func TestCmpAnyEdgeCases(t *testing.T) {
	// 浮点数比较
	result, err := cmpAny(3.5, 3.6, "<")
	assert.NoError(t, err)
	assert.True(t, result)

	// 负数比较
	result, err = cmpAny(-5, -3, "<")
	assert.NoError(t, err)
	assert.True(t, result)

	// 零值比较
	result, err = cmpAny(0, 0, "==")
	assert.NoError(t, err)
	assert.True(t, result)
}
