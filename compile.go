/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 10:55:31
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 11:08:22
 * @FilePath: \go-jsonpath\compile.go
 * @Description: JSONPath 表达式编译器，将字符串表达式编译为可执行对象
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "fmt"

// JsonPathLookup 解析并执行 JSONPath 查询（便捷函数）
//
// 参数：
//   - obj: 要查询的对象
//   - jpath: JSONPath 表达式字符串
//
// 返回：
//   - 查询结果
//   - 错误（如果有）
func JsonPathLookup(obj any, jpath string) (any, error) {
	c, err := Compile(jpath)
	if err != nil {
		return nil, err
	}
	return c.Lookup(obj)
}

// MustCompile 编译 JSONPath 表达式，失败时 panic
//
// 参数：
//   - jpath: JSONPath 表达式字符串
//
// 返回：
//   - 编译后的 Compiled 对象
func MustCompile(jpath string) *Compiled {
	c, err := Compile(jpath)
	if err != nil {
		panic(err)
	}
	return c
}

// Compile 编译 JSONPath 表达式为可执行对象
//
// 参数：
//   - jpath: JSONPath 表达式字符串，必须以 $ 或 @ 开头
//
// 返回：
//   - 编译后的 Compiled 对象
//   - 解析错误（如果有）
func Compile(jpath string) (*Compiled, error) {
	tokens, err := tokenize(jpath)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, ErrEmptyPath
	}
	if tokens[0] != "@" && tokens[0] != "$" {
		return nil, ErrInvalidPath
	}
	tokens = tokens[1:]

	res := Compiled{
		path:  jpath,
		steps: make([]step, len(tokens)),
	}

	for i, token := range tokens {
		op, key, args, err := parseToken(token)
		if err != nil {
			return nil, err
		}
		res.steps[i] = step{op, key, args}
	}

	return &res, nil
}

// String 返回 Compiled 对象的字符串表示
func (c *Compiled) String() string {
	return fmt.Sprintf("Compiled lookup: %s", c.path)
}
