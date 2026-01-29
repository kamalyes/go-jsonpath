/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 17:38:02
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 17:55:01
 * @FilePath: \go-jsonpath\compare.go
 * @Description: JSONPath 比较运算实现，支持数值和字符串的比较操作
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"strconv"
)

// cmpAny 比较两个任意类型的值
//
// 参数：
//   - obj1: 左操作数
//   - obj2: 右操作数
//   - op: 比较操作符（<, <=, ==, >=, >, !=, lt, le, eq, ge, gt, ne）
//
// 返回：
//   - 比较结果
//   - 错误（如果有）
func cmpAny(obj1, obj2 any, op string) (bool, error) {
	// 标准化操作符：支持 lt, le, eq, ge, gt, ne
	switch op {
	case OpLt:
		op = OpLessThan
	case OpLe:
		op = OpLessOrEqual
	case OpEq:
		op = OpEqual
	case OpGe:
		op = OpGreaterOrEqual
	case OpGt:
		op = OpGreaterThan
	case OpNe:
		op = OpNotEqual
	case OpLessThan, OpLessOrEqual, OpEqual, OpGreaterOrEqual, OpGreaterThan, OpNotEqual:
		// 已经是标准操作符
	default:
		return false, fmt.Errorf("unsupported operator: %s (use <, <=, ==, >=, >, !=, lt, le, eq, ge, gt, ne)", op)
	}

	// 处理字符串比较（带引号的）
	str1, isStr1 := obj1.(string)
	str2, isStr2 := obj2.(string)

	// 如果 obj2 是字符串且带引号，去掉引号
	if isStr2 && len(str2) >= 2 && (str2[0] == '\'' || str2[0] == '"') {
		str2 = str2[1 : len(str2)-1]
		obj2 = str2
	}

	// 如果 obj1 是字符串且带引号，去掉引号
	if isStr1 && len(str1) >= 2 && (str1[0] == '\'' || str1[0] == '"') {
		str1 = str1[1 : len(str1)-1]
		obj1 = str1
	}

	// 尝试将字符串转换为数字进行比较
	if isStr2 && !isStr1 {
		if num, err := strconv.ParseFloat(str2, 64); err == nil {
			obj2 = num
		}
	}

	if isStr1 && !isStr2 {
		if num, err := strconv.ParseFloat(str1, 64); err == nil {
			obj1 = num
		}
	}

	// 转换为 float64 进行数值比较
	num1, isNum1 := toFloat64(obj1)
	num2, isNum2 := toFloat64(obj2)

	if isNum1 && isNum2 {
		return compareNumbers(num1, num2, op), nil
	}

	// 字符串比较
	s1 := fmt.Sprintf("%v", obj1)
	s2 := fmt.Sprintf("%v", obj2)
	return compareStrings(s1, s2, op), nil
}

// toFloat64 尝试将值转换为 float64
func toFloat64(v any) (float64, bool) {
	switch val := v.(type) {
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case float32:
		return float64(val), true
	case float64:
		return val, true
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

// compareNumbers 比较两个数字
func compareNumbers(a, b float64, op string) bool {
	switch op {
	case OpLessThan:
		return a < b
	case OpLessOrEqual:
		return a <= b
	case OpEqual:
		return a == b
	case OpGreaterOrEqual:
		return a >= b
	case OpGreaterThan:
		return a > b
	case OpNotEqual:
		return a != b
	}
	return false
}

// compareStrings 比较两个字符串
func compareStrings(a, b, op string) bool {
	switch op {
	case OpLessThan:
		return a < b
	case OpLessOrEqual:
		return a <= b
	case OpEqual:
		return a == b
	case OpGreaterOrEqual:
		return a >= b
	case OpGreaterThan:
		return a > b
	case OpNotEqual:
		return a != b
	}
	return false
}

// isNumber 判断值是否为数字类型
func isNumber(o any) bool {
	_, ok := toFloat64(o)
	return ok
}
