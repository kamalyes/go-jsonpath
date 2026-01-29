/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 15:32:56
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 16:58:33
 * @FilePath: \go-jsonpath\filter.go
 * @Description: JSONPath 过滤器实现，支持条件表达式和正则匹配
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// getFiltered 根据过滤条件筛选对象
//
// 参数：
//   - obj: 要过滤的对象（Slice 或 Map）
//   - root: 根对象（用于 $ 引用）
//   - filter: 过滤表达式
//
// 返回：
//   - 过滤后的结果数组
//   - 错误（如果有）
func getFiltered(obj, root any, filter string) ([]any, error) {
	lp, op, rp, err := parseFilter(filter)
	if err != nil {
		return nil, err
	}

	value := reflect.ValueOf(obj)
	switch value.Kind() {
	case reflect.Slice:
		return filterSlice(value, root, lp, op, rp)
	case reflect.Map:
		return filterMap(value, root, lp, op, rp)
	default:
		return nil, fmt.Errorf("don't support filter on this type: %v", value.Kind())
	}
}

// filterSlice 过滤 Slice
func filterSlice(value reflect.Value, root any, lp, op, rp string) ([]any, error) {
	length := value.Len()
	// 预分配容量，假设大约一半元素会匹配
	res := make([]any, 0, length/2)

	if op == OpRegex {
		pat, err := regFilterCompile(rp)
		if err != nil {
			return nil, err
		}
		// 优化：对于 []any，避免反射
		if slice, ok := value.Interface().([]any); ok {
			for _, tmp := range slice {
				ok, err := evalRegFilter(tmp, root, lp, pat)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		} else {
			for i := 0; i < length; i++ {
				tmp := value.Index(i).Interface()
				ok, err := evalRegFilter(tmp, root, lp, pat)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		}
	} else {
		// 优化：对于 []any，避免反射
		if slice, ok := value.Interface().([]any); ok {
			for _, tmp := range slice {
				ok, err := evalFilter(tmp, root, lp, op, rp)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		} else {
			for i := 0; i < length; i++ {
				tmp := value.Index(i).Interface()
				ok, err := evalFilter(tmp, root, lp, op, rp)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		}
	}

	return res, nil
}

// filterMap 过滤 Map
func filterMap(value reflect.Value, root any, lp, op, rp string) ([]any, error) {
	// 预分配容量
	res := make([]any, 0, value.Len()/2)

	if op == OpRegex {
		pat, err := regFilterCompile(rp)
		if err != nil {
			return nil, err
		}
		// 优化：对于 map[string]any，避免反射
		if jsonMap, ok := value.Interface().(map[string]any); ok {
			for _, tmp := range jsonMap {
				ok, err := evalRegFilter(tmp, root, lp, pat)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		} else {
			for _, kv := range value.MapKeys() {
				tmp := value.MapIndex(kv).Interface()
				ok, err := evalRegFilter(tmp, root, lp, pat)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		}
	} else {
		// 优化：对于 map[string]any，避免反射
		if jsonMap, ok := value.Interface().(map[string]any); ok {
			for _, tmp := range jsonMap {
				ok, err := evalFilter(tmp, root, lp, op, rp)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		} else {
			for _, kv := range value.MapKeys() {
				tmp := value.MapIndex(kv).Interface()
				ok, err := evalFilter(tmp, root, lp, op, rp)
				if err != nil {
					return nil, err
				}
				if ok {
					res = append(res, tmp)
				}
			}
		}
	}

	return res, nil
}

// parseFilter 解析过滤表达式
//
// 示例：
//   - @.isbn                 => @.isbn, exists, nil
//   - !@.isbn                => @.isbn, not_exists, nil
//   - @.price < 10           => @.price, <, 10
//   - @.price <= $.expensive => @.price, <=, $.expensive
//   - @.author =~ /.*REES/i  => @.author, =~, /.*REES/i
//   - count(@.book) > 0      => count(@.book), >, 0
func parseFilter(filter string) (lp string, op string, rp string, err error) {
	// 检查是否以 ! 开头（取反）
	filter = strings.TrimSpace(filter)
	isNegated := false
	if strings.HasPrefix(filter, "!") {
		isNegated = true
		filter = strings.TrimSpace(filter[1:])
	}

	tmp := ""
	stage := 0
	quoteChar := rune(0)
	parenDepth := 0

	for idx, c := range filter {
		switch c {
		case '\'', '"':
			tmp += string(c) // 保留引号
			if quoteChar == 0 {
				quoteChar = c
			} else if c == quoteChar {
				quoteChar = 0
			}
			continue
		case '(':
			if quoteChar == 0 {
				parenDepth++
			}
			tmp += string(c)
			continue
		case ')':
			if quoteChar == 0 {
				parenDepth--
			}
			tmp += string(c)
			continue
		case ' ':
			if quoteChar != 0 || parenDepth > 0 {
				tmp += string(c)
				continue
			}
			if tmp != "" {
				switch stage {
				case 0:
					lp = tmp
				case 1:
					op = tmp
				case 2:
					rp = tmp
				}
				tmp = ""
				stage++
				if stage > 2 {
					return "", "", "", fmt.Errorf("invalid char at %d: `%c`", idx, c)
				}
			}
		default:
			tmp += string(c)
		}
	}

	if tmp != "" {
		switch stage {
		case 0:
			lp = tmp
			if strings.HasSuffix(lp, ")") || stage == 0 {
				if isNegated {
					op = OpNotExists
				} else {
					op = OpExists
				}
			}
		case 1:
			op = tmp
		case 2:
			rp = tmp
		}
	}

	// 如果有取反但有操作符，需要特殊处理
	if isNegated && op != OpExists && op != OpNotExists {
		return "", "", "", fmt.Errorf("negation (!) can only be used with existence checks")
	}

	return lp, op, rp, err
}

// regFilterCompile 编译正则表达式过滤规则
func regFilterCompile(rule string) (*regexp.Regexp, error) {
	runes := []rune(rule)
	if len(runes) <= 2 {
		return nil, ErrEmptyRule
	}

	if runes[0] != '/' || runes[len(runes)-1] != '/' {
		return nil, fmt.Errorf("%w: should be in `/pattern/` form", ErrInvalidSyntax)
	}

	runes = runes[1 : len(runes)-1]
	return regexp.Compile(string(runes))
}

// evalRegFilter 评估正则表达式过滤条件
func evalRegFilter(obj, root any, lp string, pat *regexp.Regexp) (bool, error) {
	if pat == nil {
		return false, ErrNilPattern
	}

	lpV, err := getLpValue(obj, root, lp)
	if err != nil {
		return false, err
	}

	switch v := lpV.(type) {
	case string:
		return pat.MatchString(v), nil
	default:
		return false, errors.New("only string can match with regular expression")
	}
}

// evalFilter 评估过滤条件
func evalFilter(obj, root any, lp, op, rp string) (bool, error) {
	if op == "" {
		op = OpExists
	}

	// 对于 exists 和 not_exists 检查，特殊处理以避免 key not found 错误
	if op == OpExists || op == OpNotExists {
		lpV, err := getLpValue(obj, root, lp)
		if err != nil {
			// 如果是 key not found 错误，说明键不存在
			if err == ErrKeyNotFound || strings.Contains(err.Error(), "key not found") {
				return op == OpNotExists, nil
			}
			return false, err
		}

		exists := false
		if strings.HasSuffix(lp, ")") {
			switch v := lpV.(type) {
			case bool:
				exists = v
			case int, int8, int16, int32, int64, float32, float64:
				exists = v != 0
			default:
				exists = lpV != nil
			}
		} else {
			exists = lpV != nil
		}

		if op == OpNotExists {
			return !exists, nil
		}
		return exists, nil
	}

	// 对于比较操作，获取左值
	lpV, err := getLpValue(obj, root, lp)
	if err != nil {
		// 如果是 key not found 错误，对于比较操作也返回 false（不匹配）
		if err == ErrKeyNotFound || strings.Contains(err.Error(), "key not found") {
			return false, nil
		}
		return false, err
	}

	if op == OpRegex {
		return false, fmt.Errorf("not implemented yet")
	}

	var rpV any
	if strings.HasPrefix(rp, "@.") {
		rpV, err = filterGetFromExplicitPath(obj, rp)
		if err != nil {
			return false, err
		}
	} else if strings.HasPrefix(rp, "$.") {
		rpV, err = filterGetFromExplicitPath(root, rp)
		if err != nil {
			return false, err
		}
	} else {
		rpV = rp
	}

	return cmpAny(lpV, rpV, op)
}

// getLpValue 获取左操作数的值
func getLpValue(obj, root any, lp string) (any, error) {
	if strings.HasSuffix(lp, ")") {
		return evalFilterFunc(obj, root, lp)
	}

	if strings.HasPrefix(lp, "@.") {
		return filterGetFromExplicitPath(obj, lp)
	}

	if strings.HasPrefix(lp, "$.") {
		return filterGetFromExplicitPath(root, lp)
	}

	return lp, nil
}

// filterGetFromExplicitPath 从显式路径获取值（用于过滤器内部）
func filterGetFromExplicitPath(obj any, path string) (any, error) {
	steps, err := tokenize(path)
	if err != nil {
		return nil, err
	}
	if steps[0] != "@" && steps[0] != "$" {
		return nil, ErrInvalidPath
	}
	steps = steps[1:]

	xobj := obj
	for _, s := range steps {
		op, key, args, err := parseToken(s)
		if err != nil {
			return nil, err
		}

		switch op {
		case opKey:
			xobj, err = getKey(xobj, key)
			if err != nil {
				return nil, err
			}
		case opIdx:
			if len(args.([]int)) != 1 {
				return nil, fmt.Errorf("don't support multiple index in filter")
			}
			xobj, err = getKey(xobj, key)
			if err != nil {
				return nil, err
			}
			xobj, err = getIdx(xobj, args.([]int)[0])
			if err != nil {
				return nil, err
			}
		case opFunc:
			xobj, err = getKey(xobj, key)
			if err != nil {
				return nil, err
			}
			xobj, err = evalFunc(xobj, key)
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unsupported jsonpath operation %s in filter", op)
		}
	}

	return xobj, nil
}
