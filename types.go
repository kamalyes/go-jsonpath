/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 09:15:23
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 10:37:18
 * @FilePath: \go-jsonpath\types.go
 * @Description: JSONPath 核心类型定义和错误常量
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "errors"

// 操作类型常量
const (
	opRoot      = "root"
	opKey       = "key"
	opIdx       = "idx"
	opRange     = "range"
	opFilter    = "filter"
	opRecursive = "recursive"
	opFunc      = "func"
	opScan      = "scan"
)

// 比较操作符常量
const (
	OpLessThan       = "<"  // 小于
	OpLessOrEqual    = "<=" // 小于等于
	OpEqual          = "==" // 等于
	OpGreaterOrEqual = ">=" // 大于等于
	OpGreaterThan    = ">"  // 大于
	OpNotEqual       = "!=" // 不等于
	OpRegex          = "=~" // 正则匹配

	// 文本形式的操作符
	OpLt = "lt" // 小于（文本形式）
	OpLe = "le" // 小于等于（文本形式）
	OpEq = "eq" // 等于（文本形式）
	OpGe = "ge" // 大于等于（文本形式）
	OpGt = "gt" // 大于（文本形式）
	OpNe = "ne" // 不等于（文本形式）

	// 特殊操作符
	OpExists    = "exists"     // 存在性检查
	OpNotExists = "not_exists" // 不存在检查
	OpIn        = "in"         // 在集合中
	OpNin       = "nin"        // 不在集合中
)

// 函数名常量
const (
	FuncLength = "length" // 获取长度
	FuncCount  = "count"  // 计数
	FuncMatch  = "match"  // 正则完全匹配
	FuncSearch = "search" // 正则部分匹配
	FuncMin    = "min"    // 最小值
	FuncMax    = "max"    // 最大值
)

// 错误定义
var (
	// 路径相关错误
	ErrEmptyPath   = errors.New("empty path")
	ErrInvalidPath = errors.New("should start with '$' or '@'")

	// 数据访问错误
	ErrGetFromNullObj = errors.New("get attribute from null object")
	ErrKeyNotFound    = errors.New("key not found in object")
	ErrNotSlice       = errors.New("object is not slice")
	ErrNotMap         = errors.New("object is not map")

	// 索引相关错误
	ErrIndexOutRange = errors.New("index out of range")

	// 过滤器相关错误
	ErrEmptyRule     = errors.New("empty rule")
	ErrInvalidSyntax = errors.New("invalid syntax")
	ErrNilPattern    = errors.New("nil pattern")
)

// Compiled 表示编译后的 JSONPath 表达式
type Compiled struct {
	path  string
	steps []step
}

// step 表示 JSONPath 中的一个操作步骤
type step struct {
	op   string // 操作类型：key, idx, range, filter, recursive, func
	key  string // 键名或函数名
	args any    // 操作参数（索引数组、范围、过滤器等）
}
