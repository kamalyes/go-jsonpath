# go-jsonpath

[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/kamalyes/go-jsonpath)](https://github.com/kamalyes/go-jsonpath)
[![GoDoc](https://godoc.org/github.com/kamalyes/go-jsonpath?status.svg)](https://godoc.org/github.com/kamalyes/go-jsonpath)
[![License](https://img.shields.io/github/license/kamalyes/go-jsonpath)](https://github.com/kamalyes/go-jsonpath/blob/main/LICENSE)

⚡ 一个高性能、功能完整的 Go 语言 JSONPath 实现，支持复杂查询、过滤器、函数等特性

## ✨ 特性

- 🚀 **高性能** - 编译一次，多次查询，性能优异
- 📝 **完整语法** - 支持 JSONPath 标准语法和扩展特性
- 🔍 **强大过滤** - 支持复杂的过滤器表达式和正则匹配
- 🛠️ **内置函数** - length、min、max、count 等实用函数
- 🎯 **类型安全** - 完善的错误处理和类型检查
- 📦 **零依赖** - 核心库无外部依赖（测试使用 testify）
- 🧪 **测试完善** - 100% 测试覆盖率，包含性能测试

## 📦 安装

```bash
go get github.com/kamalyes/go-jsonpath
```

## 🚀 快速开始

### 基础用法

```go
package main

import (
    "fmt"
    "github.com/kamalyes/go-jsonpath"
)

func main() {
    data := map[string]any{
        "store": map[string]any{
            "book": []any{
                map[string]any{"title": "Go 编程", "author": "张三", "price": 45.0},
                map[string]any{"title": "Python 编程", "author": "李四", "price": 38.0},
            },
        },
    }

    // 方式 1：一步查询（简单场景）
    result, _ := jsonpath.JsonPathLookup(data, "$.store.book[0].title")
    fmt.Println(result) // 输出: Go 编程

    // 方式 2：编译后查询（推荐，可复用）
    compiled, _ := jsonpath.Compile("$.store.book[*].price")
    prices, _ := compiled.Lookup(data)
    fmt.Println(prices) // 输出: [45 38]
}
```

### 常用查询示例

```go
// 基础路径访问
jsonpath.JsonPathLookup(data, "$.store.book[0].title")  // "Go 编程"

// 数组索引
jsonpath.JsonPathLookup(data, "$.store.book[0,1].author")  // ["张三", "李四"]

// 数组切片
jsonpath.JsonPathLookup(data, "$.store.book[0:2].title")  // ["Go 编程", "Python 编程"]

// 通配符
jsonpath.JsonPathLookup(data, "$.store.book[*].price")  // [45, 38]

// 递归搜索
jsonpath.JsonPathLookup(data, "$..author")  // ["张三", "李四"]

// 过滤器
jsonpath.JsonPathLookup(data, "$.store.book[?(@.price < 40)]")

// 函数调用
jsonpath.JsonPathLookup(data, "$.store.book.length()")  // 2
```

## 📖 语法文档

完整的 JSONPath 语法说明、详细示例和使用场景请查看：**[JSONPATH_SYNTAX.md](JSONPATH_SYNTAX.md)**

## 🎯 实际应用场景

### 场景 1：API 响应解析

```go
weatherData := map[string]any{
    "code": 200,
    "data": map[string]any{
        "city": "杭州",
        "forecast": []any{
            map[string]any{"date": "14日", "type": "多云", "high": "24"},
            map[string]any{"date": "15日", "type": "中到大雨", "high": "22"},
            map[string]any{"date": "16日", "type": "多云", "high": "25"},
        },
    },
}

// 获取所有天气类型
types, _ := jsonpath.JsonPathLookup(weatherData, "$.data.forecast[*].type")
// ["多云", "中到大雨", "多云"]

// 获取包含"雨"的天气预报
rainy, _ := jsonpath.JsonPathLookup(weatherData, "$.data.forecast[?(@.type =~ /.*雨.*/)]")
```

### 场景 2：配置文件查询

```go
config := map[string]any{
    "database": map[string]any{
        "connections": []any{
            map[string]any{"name": "primary", "host": "localhost", "port": 5432},
            map[string]any{"name": "replica", "host": "replica.db", "port": 5432},
        },
    },
}

// 查找主数据库配置
primary, _ := jsonpath.JsonPathLookup(config, "$.database.connections[?(@.name == \"primary\")]")
```

### 场景 3：数据验证

```go
// 检查是否存在某个字段
result, _ := jsonpath.JsonPathLookup(data, "$[?(@.email)]")
if len(result.([]any)) == 0 {
    fmt.Println("缺少 email 字段")
}

// 验证数值范围
invalid, _ := jsonpath.JsonPathLookup(data, "$[?(@.age < 0 || @.age > 150)]")
```

## 🔧 API 文档

### 核心函数

```go
// JsonPathLookup 一步查询（简单场景）
func JsonPathLookup(data any, path string) (any, error)

// Compile 编译 JSONPath 表达式（推荐，可复用）
func Compile(path string) (*Compiled, error)

// Lookup 使用编译后的表达式查询数据
func (c *Compiled) Lookup(data any) (any, error)
```

### 错误处理

```go
result, err := jsonpath.JsonPathLookup(data, "$.invalid.path")
if err != nil {
    switch {
    case errors.Is(err, jsonpath.ErrEmptyPath):
        // 处理空路径错误
    case errors.Is(err, jsonpath.ErrKeyNotFound):
        // 处理键不存在错误
    case errors.Is(err, jsonpath.ErrIndexOutRange):
        // 处理索引越界错误
    default:
        // 其他错误
    }
}
```

## 📊 性能测试

```bash
# 运行所有性能测试
go test -bench=. -benchmem

# 运行特定模块的性能测试
go test -bench=BenchmarkCompile -benchmem
go test -bench=BenchmarkLookup -benchmem
```

性能参考（具体数值取决于硬件）：
- 编译：~1-5 μs/op
- 简单查询：~0.5-2 μs/op
- 复杂过滤：~5-20 μs/op

## 🧪 测试

```bash
# 运行所有测试
go test -v

# 查看测试覆盖率
go test -cover

# 生成覆盖率报告
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m '✨ feat: Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启 Pull Request

### 提交规范

| Emoji | 类型 | 说明 |
|:-----:|------|------|
| ✨ | feat | 新功能 |
| 🐛 | fix | 修复 bug |
| 📝 | docs | 文档更新 |
| ♻️ | refactor | 代码重构 |
| ⚡ | perf | 性能优化 |
| ✅ | test | 测试相关 |
| 🔧 | chore | 配置/构建 |

示例：`git commit -m "✨ feat(filter): 支持 in/nin 操作符"`

## 📄 许可证

[MIT License](LICENSE)

## 🔗 相关资源

- [JSONPath 语法完整文档](JSONPATH_SYNTAX.md)
- [JSONPath 规范草案](https://goessner.net/articles/JsonPath/)
- [RFC 9535 - JSONPath](https://www.rfc-editor.org/rfc/rfc9535.html)
- [在线测试工具](http://jsonpath.herokuapp.com/)
