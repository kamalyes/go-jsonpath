/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 10:03:12
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 10:38:56
 * @FilePath: \go-jsonpath\parser.go
 * @Description: JSONPath token 解析器，将 token 解析为操作类型和参数
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"strconv"
	"strings"
)

// parseToken 解析单个 token，返回操作类型、键名和参数
//
// 参数：
//   - token: 待解析的 token 字符串
//
// 返回：
//   - op: 操作类型（key, idx, range, filter, recursive, func 等）
//   - key: 键名或函数名
//   - args: 操作参数
//   - err: 解析错误（如果有）
func parseToken(token string) (op string, key string, args any, err error) {
	// 特殊 token 处理
	switch token {
	case "$":
		return opRoot, "$", nil, nil
	case "*":
		return opScan, "*", nil, nil
	case "..":
		return opRecursive, "..", nil, nil
	}

	// 查找括号位置
	bracketIdx := strings.Index(token, "[")
	if bracketIdx < 0 {
		return parseSimpleToken(token)
	}

	return parseBracketToken(token, bracketIdx)
}

// parseSimpleToken 解析简单 token（无括号）
func parseSimpleToken(token string) (op string, key string, args any, err error) {
	// 检查是否是函数调用（如 length()）
	if strings.HasSuffix(token, "()") {
		funcName := strings.TrimSuffix(token, "()")
		return opFunc, funcName, nil, nil
	}
	return opKey, token, nil, nil
}

// parseBracketToken 解析带括号的 token（如 key[0], key[0:5], key[?(...)]）
func parseBracketToken(token string, bracketIdx int) (op string, key string, args any, err error) {
	key = token[:bracketIdx]
	tail := token[bracketIdx:]

	// 验证括号格式
	if len(tail) < 3 {
		return "", "", nil, fmt.Errorf("invalid bracket syntax: %s", tail)
	}

	// 提取括号内容
	content := tail[1 : len(tail)-1]

	// 根据内容类型分发解析
	switch {
	case strings.HasPrefix(content, "?"):
		return parseFilterToken(key, content)
	case content == "*":
		return opRange, key, [2]any{nil, nil}, nil
	case strings.Contains(content, ":"):
		return parseRangeToken(key, content)
	default:
		return parseIndexToken(key, content)
	}
}

// parseFilterToken 解析过滤器 token（如 [?(@.price < 10)]）
func parseFilterToken(key, content string) (op string, k string, args any, err error) {
	// 移除开头的 ?
	filterExpr := strings.TrimSpace(content[1:])

	// 移除外层括号（如果有）
	filterExpr = trimOuterParentheses(filterExpr)

	return opFilter, key, filterExpr, nil
}

// parseRangeToken 解析范围 token（如 [0:5], [:5], [2:]）
func parseRangeToken(key, content string) (op string, k string, args any, err error) {
	parts := strings.Split(content, ":")
	if len(parts) != 2 {
		return "", "", nil, fmt.Errorf("invalid range syntax, expected 'from:to', got: %s", content)
	}

	from := parseRangeBound(parts[0])
	to := parseRangeBound(parts[1])

	return opRange, key, [2]any{from, to}, nil
}

// parseIndexToken 解析索引 token（如 [0], [0,1,2]）
func parseIndexToken(key, content string) (op string, k string, args any, err error) {
	// 优化：单个索引的快速路径
	if !strings.Contains(content, ",") {
		idx, err := strconv.Atoi(strings.TrimSpace(content))
		if err != nil {
			return "", "", nil, fmt.Errorf("invalid index: %s", content)
		}
		return opIdx, key, []int{idx}, nil
	}

	// 多个索引
	parts := strings.Split(content, ",")
	indices := make([]int, 0, len(parts))

	for _, part := range parts {
		idx, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return "", "", nil, fmt.Errorf("invalid index: %s", part)
		}
		indices = append(indices, idx)
	}

	return opIdx, key, indices, nil
}

// trimOuterParentheses 移除字符串外层的括号
func trimOuterParentheses(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		return strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

// parseRangeBound 解析范围边界值（空字符串返回 nil，否则返回整数）
func parseRangeBound(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	val, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return val
}
