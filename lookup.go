/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 13:27:19
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 22:37:05
 * @FilePath: \go-jsonpath\lookup.go
 * @Description: JSONPath 查询执行器，在对象上执行编译后的查询表达式
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"reflect"
)

// Lookup 在给定对象上执行编译后的 JSONPath 查询
//
// 参数：
//   - obj: 要查询的对象
//
// 返回：
//   - 查询结果
//   - 错误（如果有）
func (c *Compiled) Lookup(obj any) (any, error) {
	root := obj // 保存根对象用于过滤器中的 $ 引用
	var err error
	for i, s := range c.steps {
		switch s.op {
		case opKey:
			// 如果 obj 是数组（来自递归搜索或过滤），从每个元素中提取 key
			if arr, ok := obj.([]any); ok {
				// 预分配容量
				results := make([]any, 0, len(arr))
				for _, item := range arr {
					if val, err := getKey(item, s.key); err == nil {
						// 如果结果也是数组，展平
						if subArr, ok := val.([]any); ok {
							results = append(results, subArr...)
						} else {
							results = append(results, val)
						}
					}
				}
				obj = results
			} else {
				obj, err = getKey(obj, s.key)
				if err != nil {
					return nil, err
				}
			}

		case opIdx:
			if len(s.key) > 0 {
				obj, err = getKey(obj, s.key)
				if err != nil {
					return nil, err
				}
			}

			indices := s.args.([]int)
			if len(indices) > 1 {
				// 预分配容量
				res := make([]any, 0, len(indices))
				for _, x := range indices {
					tmp, err := getIdx(obj, x)
					if err != nil {
						return nil, err
					}
					res = append(res, tmp)
				}
				obj = res
			} else if len(indices) == 1 {
				obj, err = getIdx(obj, indices[0])
				if err != nil {
					return nil, err
				}
			} else {
				return nil, fmt.Errorf("cannot index on empty slice")
			}

		case opRange:
			if len(s.key) > 0 {
				obj, err = getKey(obj, s.key)
				if err != nil {
					return nil, err
				}
			}
			if argsv, ok := s.args.([2]any); ok {
				obj, err = getRange(obj, argsv[0], argsv[1])
				if err != nil {
					return nil, err
				}
			} else {
				return nil, fmt.Errorf("range args length should be 2")
			}

		case opFilter:
			// 如果有 key，需要先提取 key 对应的值
			if len(s.key) > 0 {
				// 如果 obj 是数组（可能来自递归搜索），需要从每个元素中提取 key
				if arr, isArray := obj.([]any); isArray {
					// 预分配容量
					extracted := make([]any, 0, len(arr))
					for _, item := range arr {
						if val, err := getKey(item, s.key); err == nil {
							extracted = append(extracted, val)
						}
					}
					if len(extracted) > 0 {
						// 如果提取到多个，需要合并
						if len(extracted) == 1 {
							obj = extracted[0]
						} else {
							// 多个结果，需要对每个应用过滤器
							allFiltered := make([]any, 0, len(extracted))
							for _, item := range extracted {
								filtered, err := getFiltered(item, root, s.args.(string))
								if err != nil {
									continue
								}
								allFiltered = append(allFiltered, filtered...)
							}
							obj = allFiltered
							continue
						}
					} else {
						obj = []any{}
						continue
					}
				} else {
					obj, err = getKey(obj, s.key)
					if err != nil {
						return nil, err
					}
				}
			}

			// 应用过滤器（使用原始 root 对象）
			obj, err = getFiltered(obj, root, s.args.(string))
			if err != nil {
				return nil, err
			}

		case opRecursive:
			obj = getAllDescendants(obj)
			// 启发式优化：如果下一步是 key 操作，排除 slice 避免重复匹配
			if i+1 < len(c.steps) && c.steps[i+1].op == opKey {
				if candidates, ok := obj.([]any); ok {
					// 预分配容量
					filtered := make([]any, 0, len(candidates))
					for _, cand := range candidates {
						v := reflect.ValueOf(cand)
						if v.Kind() != reflect.Slice {
							filtered = append(filtered, cand)
						}
					}
					obj = filtered
				}
			}

		case opFunc:
			obj, err = evalFunc(obj, s.key)
			if err != nil {
				return nil, err
			}

		default:
			return nil, fmt.Errorf("unsupported jsonpath operation: %s", s.op)
		}
	}
	return obj, nil
}
