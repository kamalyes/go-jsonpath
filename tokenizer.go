/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 09:28:07
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 10:12:35
 * @FilePath: \go-jsonpath\tokenizer.go
 * @Description: JSONPath 词法分析器，将表达式字符串分解为 token 列表
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"fmt"
	"strings"
)

// tokenize 将 JSONPath 表达式字符串分解为 token 列表
//
// 参数：
//   - query: JSONPath 表达式字符串
//
// 返回：
//   - token 列表
//   - 解析错误（如果有）
func tokenize(query string) ([]string, error) {
	if query == "" {
		return nil, ErrEmptyPath
	}

	// 预分配容量，减少扩容
	tokens := make([]string, 0, 8)
	token := ""
	quoteChar := rune(0)

	for idx, x := range query {
		if quoteChar != 0 {
			if x == quoteChar {
				quoteChar = 0
			} else {
				token += string(x)
			}
			continue
		}

		if x == '"' {
			if token == "." {
				token = ""
			}
			quoteChar = x
			continue
		}

		token += string(x)

		if idx == 0 {
			if token == "$" || token == "@" {
				tokens = append(tokens, token)
				token = ""
				continue
			}
			return nil, fmt.Errorf("should start with '$' or '@'")
		}

		if token == "." {
			continue
		}

		if token == ".." {
			if len(tokens) == 0 || tokens[len(tokens)-1] != ".." {
				tokens = append(tokens, "..")
			}
			token = "."
			continue
		}

		if strings.Contains(token, "[") {
			if x == ']' && !strings.HasSuffix(token, "\\]") {
				if token[0] == '.' {
					tokens = append(tokens, token[1:])
				} else {
					tokens = append(tokens, token)
				}
				token = ""
				continue
			}
		} else {
			if x == '.' {
				if token[0] == '.' {
					tokens = append(tokens, token[1:len(token)-1])
				} else {
					tokens = append(tokens, token[:len(token)-1])
				}
				token = "."
				continue
			}
		}
	}

	if quoteChar != 0 {
		token = string(quoteChar) + token
	}

	if len(token) > 0 {
		token = strings.TrimPrefix(token, ".")
		if token == "*" {
			if len(tokens) > 0 && tokens[len(tokens)-1] == ".." {
				// $..* 中的 * 是冗余的，不添加
			} else if len(tokens) == 0 || tokens[len(tokens)-1] != "*" {
				tokens = append(tokens, token)
			}
		} else if token != "" {
			tokens = append(tokens, token)
		}
	}

	return tokens, nil
}
