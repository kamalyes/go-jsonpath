/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 11:16:08
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 22:35:18
 * @FilePath: \go-jsonpath\accessor.go
 * @Description: JSONPath 数据访问器，提供从对象中获取键值、索引、范围等操作
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"reflect"
	"strings"
)

// getKey 从对象中获取指定键的值
//
// 支持的类型：
//   - Map: 直接获取键值
//   - Slice: 从所有元素中获取键值（返回数组）
//   - Struct: 通过字段名或 json tag 获取
//   - Ptr/Interface: 自动解包
func getKey(obj any, key string) (any, error) {
	if reflect.TypeOf(obj) == nil {
		return nil, ErrGetFromNullObj
	}

	value := reflect.ValueOf(obj)
	switch value.Kind() {
	case reflect.Map:
		return getKeyFromMap(obj, key, value)
	case reflect.Slice:
		return getKeyFromSlice(obj, key, value)
	case reflect.Ptr:
		return unwrapPtr(value, key)
	case reflect.Interface:
		return unwrapInterface(value, key)
	case reflect.Struct:
		return getKeyFromStruct(value, key)
	default:
		return nil, ErrNotMap
	}
}

// getKeyFromMap 从 Map 中获取键值
func getKeyFromMap(obj any, key string, value reflect.Value) (any, error) {
	// 优化：如果是标准 JSON map，直接访问（避免反射）
	if jsonMap, ok := obj.(map[string]any); ok {
		val, exists := jsonMap[key]
		if !exists {
			return nil, fmt.Errorf("%w: %s", ErrKeyNotFound, key)
		}
		return val, nil
	}

	// 通用 Map 处理 - 使用 MapIndex 直接查找
	keyValue := reflect.ValueOf(key)
	mapValue := value.MapIndex(keyValue)
	if mapValue.IsValid() {
		return mapValue.Interface(), nil
	}

	// 如果直接查找失败，遍历所有键（处理非字符串键的情况）
	for _, kv := range value.MapKeys() {
		if kv.String() == key {
			return value.MapIndex(kv).Interface(), nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrKeyNotFound, key)
}

// getKeyFromSlice 从 Slice 的所有元素中获取键值
func getKeyFromSlice(obj any, key string, value reflect.Value) (any, error) {
	// 如果 key 为空，返回 slice 本身（用于根数组过滤）
	if key == "" {
		return obj, nil
	}

	length := value.Len()
	res := make([]any, 0, length)

	// 优化：对于 []any，避免反射
	if slice, ok := obj.([]any); ok {
		for _, item := range slice {
			if v, err := getKey(item, key); err == nil {
				res = append(res, v)
			}
		}
	} else {
		for i := 0; i < length; i++ {
			tmp := value.Index(i).Interface()
			if v, err := getKey(tmp, key); err == nil {
				res = append(res, v)
			}
		}
	}
	return res, nil
}

// unwrapPtr 解包指针
func unwrapPtr(value reflect.Value, key string) (any, error) {
	realValue := value.Elem()
	if !realValue.IsValid() {
		return nil, fmt.Errorf("null pointer")
	}
	return getKey(realValue.Interface(), key)
}

// unwrapInterface 解包接口
func unwrapInterface(value reflect.Value, key string) (any, error) {
	realValue := value.Elem()
	return getKey(realValue.Interface(), key)
}

// getKeyFromStruct 从 Struct 中获取字段值
func getKeyFromStruct(value reflect.Value, key string) (any, error) {
	for i := 0; i < value.NumField(); i++ {
		valueField := value.Field(i)
		structField := value.Type().Field(i)

		// 处理嵌入结构体
		if valueField.Kind() == reflect.Struct && structField.Anonymous {
			v, _ := getKey(valueField.Interface(), key)
			if v != nil {
				return v, nil
			}
			continue
		}

		// 匹配字段名
		if structField.Name == key {
			return valueField.Interface(), nil
		}

		// 匹配 json tag
		if matchJSONTag(structField.Tag.Get("json"), key) {
			return valueField.Interface(), nil
		}
	}

	return nil, fmt.Errorf("%w: %s not found in struct", ErrKeyNotFound, key)
}

// matchJSONTag 检查 json tag 是否匹配键名
func matchJSONTag(tag, key string) bool {
	if tag == "" {
		return false
	}

	values := strings.Split(tag, ",")
	for _, tagValue := range values {
		// 跳过特殊情况：",omitempty", "-", "-,"
		if (tagValue == "" && len(values) == 2) || tagValue == "-" {
			break
		}
		if tagValue != "omitempty" && tagValue == key {
			return true
		}
	}
	return false
}

// getIdx 从数组中获取指定索引的元素（支持负索引）
func getIdx(obj any, idx int) (any, error) {
	if reflect.TypeOf(obj).Kind() != reflect.Slice {
		return nil, ErrNotSlice
	}

	length := reflect.ValueOf(obj).Len()
	actualIdx := idx
	if idx < 0 {
		actualIdx = length + idx
	}

	if actualIdx < 0 || actualIdx >= length {
		return nil, fmt.Errorf("%w: len: %v, idx: %v", ErrIndexOutRange, length, idx)
	}

	return reflect.ValueOf(obj).Index(actualIdx).Interface(), nil
}

// getRange 获取数组的切片范围
func getRange(obj, frm, to any) (any, error) {
	value := reflect.ValueOf(obj)

	switch value.Kind() {
	case reflect.Slice:
		return getRangeFromSlice(value, frm, to)
	case reflect.Map:
		return getRangeFromMap(obj, value)
	default:
		return nil, ErrNotSlice
	}
}

// getRangeFromSlice 从 Slice 获取范围
func getRangeFromSlice(value reflect.Value, frm, to any) (any, error) {
	length := value.Len()
	_frm := 0
	_to := length

	if frm != nil {
		if fv, ok := frm.(int); ok {
			if fv < 0 {
				_frm = length + fv
			} else {
				_frm = fv
			}
		}
	}

	if to != nil {
		if tv, ok := to.(int); ok {
			if tv < 0 {
				_to = length + tv + 1
			} else {
				_to = tv
			}
		}
	}

	if _frm < 0 || _frm >= length {
		return nil, fmt.Errorf("%w: len: %v, from: %v", ErrIndexOutRange, length, frm)
	}

	// 限制 _to 在有效范围内（RFC 9535）
	if _to < 0 {
		_to = 0
	}
	if _to > length {
		_to = length
	}

	resV := value.Slice(_frm, _to)
	return resV.Interface(), nil
}

// getRangeFromMap 从 Map 获取所有值（用于通配符 [*]）
func getRangeFromMap(obj any, value reflect.Value) (any, error) {
	// 优化：对于标准 JSON map，避免反射
	if jsonMap, ok := obj.(map[string]any); ok {
		res := make([]any, 0, len(jsonMap))
		for _, v := range jsonMap {
			res = append(res, v)
		}
		return res, nil
	}

	keys := value.MapKeys()
	res := make([]any, 0, len(keys))
	for _, k := range keys {
		res = append(res, value.MapIndex(k).Interface())
	}
	return res, nil
}

// getAllDescendants 递归获取对象的所有后代节点
func getAllDescendants(obj any) []any {
	// 预分配容量，减少扩容次数
	res := make([]any, 0, 32)
	var recurse func(curr any)
	recurse = func(curr any) {
		res = append(res, curr)
		v := reflect.ValueOf(curr)
		if !v.IsValid() {
			return
		}

		kind := v.Kind()
		if kind == reflect.Ptr {
			v = v.Elem()
			if !v.IsValid() {
				return
			}
			kind = v.Kind()
		}

		switch kind {
		case reflect.Map:
			// 优化：对于标准 JSON map，避免反射
			if jsonMap, ok := curr.(map[string]any); ok {
				for _, val := range jsonMap {
					recurse(val)
				}
			} else {
				for _, k := range v.MapKeys() {
					recurse(v.MapIndex(k).Interface())
				}
			}
		case reflect.Slice, reflect.Array:
			// 优化：对于 []any，避免反射
			if slice, ok := curr.([]any); ok {
				for _, item := range slice {
					recurse(item)
				}
			} else {
				for i := 0; i < v.Len(); i++ {
					recurse(v.Index(i).Interface())
				}
			}
		}
	}
	recurse(obj)
	return res
}
