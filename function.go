/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 16:05:17
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 17:22:08
 * @FilePath: \go-jsonpath\function.go
 * @Description: JSONPath 函数实现，提供 length、count、match、search 等内置函数
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// evalFunc 评估函数调用（如 length()）
//
// 参数：
//   - obj: 要操作的对象
//   - funcName: 函数名
//
// 返回：
//   - 函数执行结果
//   - 错误（如果有）
func evalFunc(obj any, funcName string) (any, error) {
	switch funcName {
	case FuncLength:
		return getLength(obj)
	default:
		return nil, fmt.Errorf("unsupported function: %s()", funcName)
	}
}

// getLength 返回数组、字符串或 Map 的长度
func getLength(obj any) (any, error) {
	if obj == nil {
		return nil, nil
	}

	switch v := obj.(type) {
	case []any:
		return len(v), nil
	case string:
		return len(v), nil
	case map[string]any:
		return len(v), nil
	default:
		rv := reflect.ValueOf(obj)
		switch rv.Kind() {
		case reflect.Array, reflect.Slice, reflect.Map, reflect.String:
			return rv.Len(), nil
		default:
			return nil, fmt.Errorf("length() not supported for type: %T", obj)
		}
	}
}

// evalFilterFunc 评估过滤器中的函数调用
func evalFilterFunc(obj, root any, expr string) (any, error) {
	parenIdx := -1
	for i, c := range expr {
		if c == '(' {
			parenIdx = i
			break
		}
	}

	if parenIdx < 0 {
		return nil, fmt.Errorf("invalid function call: %s", expr)
	}

	funcName := strings.TrimSpace(expr[:parenIdx])

	argsStart := parenIdx + 1
	argsEnd := -1
	depth := 1
	for i := argsStart; i < len(expr); i++ {
		if expr[i] == '(' {
			depth++
		} else if expr[i] == ')' {
			depth--
			if depth == 0 {
				argsEnd = i
				break
			}
		}
	}

	if argsEnd < 0 {
		return nil, fmt.Errorf("mismatched parentheses in function call: %s", expr)
	}

	argsStr := expr[argsStart:argsEnd]
	args := parseFunctionArgs(argsStr)

	switch funcName {
	case FuncCount:
		return evalCount(obj, root, args)
	case FuncMatch:
		return evalMatch(obj, root, args)
	case FuncSearch:
		return evalSearch(obj, root, args)
	case FuncLength:
		return evalLength(obj, root, args)
	default:
		return nil, fmt.Errorf("unsupported function: %s()", funcName)
	}
}

// parseFunctionArgs 解析函数参数（处理嵌套括号和引号）
func parseFunctionArgs(argsStr string) []string {
	argsStr = strings.TrimSpace(argsStr)
	if argsStr == "" {
		return nil
	}

	var args []string
	current := ""
	argDepth := 0
	quoteChar := rune(0)

	for _, c := range argsStr {
		if quoteChar != 0 {
			if c == quoteChar {
				quoteChar = 0
			}
			current += string(c)
			continue
		}
		if c == '"' || c == '\'' {
			quoteChar = c
			current += string(c)
			continue
		}
		if c == '(' {
			argDepth++
		} else if c == ')' {
			argDepth--
		} else if c == ',' && argDepth == 0 {
			trimmed := strings.TrimSpace(current)
			if trimmed != "" {
				args = append(args, trimmed)
			}
			current = ""
			continue
		}
		current += string(c)
	}

	trimmed := strings.TrimSpace(current)
	if trimmed != "" {
		args = append(args, trimmed)
	}

	if len(args) == 0 {
		return nil
	}

	return args
}

// evalCount 评估 count() 函数 - 返回节点列表的数量
func evalCount(obj, root any, args []string) (any, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("count() requires 1 argument, got %d", len(args))
	}

	arg := args[0]

	// 特殊情况：count(@) 或 count('') 返回根数组的长度
	if arg == "@" || arg == "" {
		if root == nil {
			return 0, nil
		}
		rv := reflect.ValueOf(root)
		switch rv.Kind() {
		case reflect.Array, reflect.Slice:
			return rv.Len(), nil
		default:
			return 1, nil
		}
	}

	var nodeset any
	if strings.HasPrefix(arg, "@.") {
		nodeset, _ = filterGetFromExplicitPath(obj, arg)
	} else if strings.HasPrefix(arg, "$.") {
		nodeset, _ = filterGetFromExplicitPath(root, arg)
	} else {
		return len(arg), nil
	}

	if nodeset == nil {
		return 0, nil
	}

	switch v := nodeset.(type) {
	case []any:
		return len(v), nil
	default:
		return 1, nil
	}
}

// evalMatch 评估 match() 函数 - 正则匹配（隐式锚定 ^pattern$）
func evalMatch(obj, root any, args []string) (any, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("match() requires 2 arguments (string, pattern), got %d", len(args))
	}

	strVal, err := getStringValue(obj, root, args[0])
	if err != nil {
		return false, err
	}

	pattern := strings.Trim(args[1], `"'`)
	re, err := regexp.Compile("^" + pattern + "$")
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %v", err)
	}

	return re.MatchString(strVal), nil
}

// evalSearch 评估 search() 函数 - 正则搜索（无锚定）
func evalSearch(obj, root any, args []string) (any, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("search() requires 2 arguments (string, pattern), got %d", len(args))
	}

	strVal, err := getStringValue(obj, root, args[0])
	if err != nil {
		return false, err
	}

	pattern := strings.Trim(args[1], `"'`)
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %v", err)
	}

	return re.MatchString(strVal), nil
}

// evalLength 评估过滤器中的 length() 函数
func evalLength(obj, root any, args []string) (any, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("length() requires 1 argument, got %d", len(args))
	}

	var val any
	if strings.HasPrefix(args[0], "@.") {
		val, _ = filterGetFromExplicitPath(obj, args[0])
	} else if strings.HasPrefix(args[0], "$.") {
		val, _ = filterGetFromExplicitPath(root, args[0])
	} else {
		val = args[0]
	}

	return getLength(val)
}

// getStringValue 获取字符串值（用于函数参数）
func getStringValue(obj, root any, arg string) (string, error) {
	var v any
	var err error

	if strings.HasPrefix(arg, "@.") {
		v, err = filterGetFromExplicitPath(obj, arg)
		if err != nil {
			return "", err
		}
	} else if strings.HasPrefix(arg, "$.") {
		v, err = filterGetFromExplicitPath(root, arg)
		if err != nil {
			return "", err
		}
	} else {
		return arg, nil
	}

	if v == nil {
		return "", nil
	}

	return fmt.Sprintf("%v", v), nil
}
