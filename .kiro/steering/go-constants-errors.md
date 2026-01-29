---
inclusion: always
---

# Go 错误定义规范

在编写 Go 代码时，请遵循以下错误定义规范

## 错误按模块分组

**按模块或功能分组错误，使用注释分隔**

```go
// ✅ 推荐：按模块分组

// 路径相关错误
var (
	ErrEmptyPath   = errors.New("empty path")
	ErrInvalidPath = errors.New("should start with '$' or '@'")
)

// 数据访问错误
var (
	ErrGetFromNullObj = errors.New("get attribute from null object")
	ErrKeyNotFound    = errors.New("key not found in object")
	ErrNotSlice       = errors.New("object is not slice")
	ErrNotMap         = errors.New("object is not map")
)

// 或者使用下面这种
var (
	// 索引相关错误
	ErrIndexOutRange = errors.New("index out of range")

	// 过滤器相关错误
	ErrEmptyRule     = errors.New("empty rule")
	ErrInvalidSyntax = errors.New("invalid syntax")
	ErrNilPattern    = errors.New("nil pattern")
)

// ❌ 避免：不分组，混乱排列
var (
	ErrGetFromNullObj = errors.New("get attribute from null object")
	ErrKeyNotFound    = errors.New("key not found in object")
	ErrEmptyPath      = errors.New("empty path")
	ErrInvalidPath    = errors.New("should start with '$' or '@'")
	ErrEmptyRule      = errors.New("empty rule")
	ErrInvalidSyntax  = errors.New("invalid syntax")
	ErrNotSlice       = errors.New("object is not slice")
	ErrNotMap         = errors.New("object is not map")
	ErrIndexOutRange  = errors.New("index out of range")
	ErrNilPattern     = errors.New("nil pattern")
)
```

## 核心原则

1. **按模块分组** - 相关的错误放在一起，用注释分隔
2. **清晰注释** - 每组错误前添加注释说明所属模块
3. **集中定义** - 所有错误定义在 types.go 文件中
4. **命名规范** - 错误变量以 Err 开头，使用大写驼峰
5. **错误包装** - 使用 %w 包装错误，保留错误链

## 示例

```go
// types.go
package jsonpath

import "errors"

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

// ❌ 避免：在代码中直接使用字符串错误
func process() error {
	return errors.New("something went wrong")  // 不推荐
}
```

## 4. 错误命名规范

**错误变量以 Err 开头，使用大写驼峰**

```go
// ✅ 推荐：清晰的错误命名
var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrTimeout        = errors.New("operation timeout")
	ErrUnauthorized   = errors.New("unauthorized access")
)

// ❌ 避免：不清晰的命名
var (
	NotFoundError = errors.New("not found")      // 不推荐：后缀 Error
	errNotFound   = errors.New("not found")      // 不推荐：私有错误
	ERROR_TIMEOUT = errors.New("timeout")        // 不推荐：全大写
)
```

## 5. 错误包装

**使用 %w 包装错误，保留错误链**

```go
// ✅ 推荐：使用 %w 包装错误
func process(id string) error {
	data, err := fetch(id)
	if err != nil {
		return fmt.Errorf("failed to fetch data: %w", err)
	}
	return nil
}

// ✅ 推荐：使用预定义错误 + 上下文
func getKey(obj any, key string) (any, error) {
	if obj == nil {
		return nil, ErrGetFromNullObj
	}
	
	val, exists := obj.(map[string]any)[key]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrKeyNotFound, key)
	}
	return val, nil
}

// ❌ 避免：使用 %v 丢失错误链
func process(id string) error {
	data, err := fetch(id)
	if err != nil {
		return fmt.Errorf("failed to fetch data: %v", err)  // 不推荐
	}
	return nil
}
```

## 6. 常量分组

**按功能或类型分组常量**

```go
// ✅ 推荐：按功能分组
const (
	// HTTP 状态码
	StatusOK                  = 200
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusNotFound            = 404
	StatusInternalServerError = 500
)

const (
	// 配置默认值
	DefaultTimeout     = 30 * time.Second
	DefaultMaxRetries  = 3
	DefaultBufferSize  = 1024
)

// ❌ 避免：混合不相关的常量
const (
	StatusOK       = 200
	DefaultTimeout = 30
	OpRoot         = "root"  // 不相关
)
```

## 7. 枚举类型

**使用 iota 定义枚举**

```go
// ✅ 推荐：使用 iota 定义枚举
type Status int

const (
	StatusPending Status = iota
	StatusRunning
	StatusCompleted
	StatusFailed
)

// ✅ 推荐：为枚举添加 String 方法
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusRunning:
		return "running"
	case StatusCompleted:
		return "completed"
	case StatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// ❌ 避免：手动赋值枚举
const (
	StatusPending   = 0
	StatusRunning   = 1
	StatusCompleted = 2
	StatusFailed    = 3
)
```

## 8. 常量文档注释

**为常量组添加注释说明**

```go
// ✅ 推荐：添加清晰的注释
// 操作类型常量定义了 JSONPath 支持的所有操作类型
const (
	opRoot      = "root"      // 根节点操作 $
	opKey       = "key"       // 键访问操作 .key
	opIdx       = "idx"       // 索引操作 [0]
	opRange     = "range"     // 范围操作 [0:5]
	opFilter    = "filter"    // 过滤器操作 [?(@.price < 10)]
	opRecursive = "recursive" // 递归搜索 ..
)

// 比较操作符常量支持标准符号和文本形式
const (
	OpLessThan    = "<"  // 小于
	OpLessOrEqual = "<=" // 小于等于
	OpEqual       = "==" // 等于
	OpLt          = "lt" // 小于（文本形式）
	OpLe          = "le" // 小于等于（文本形式）
	OpEq          = "eq" // 等于（文本形式）
)
```

## 9. 错误分组

**按模块或功能分组错误**

```go
// ✅ 推荐：按模块分组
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
```

## 10. 常量位置

**常量和错误定义应该放在 types.go 或专门的 constants.go 文件中**

```go
// types.go - 推荐：类型、常量、错误集中定义
package jsonpath

import "errors"

// 操作类型常量
const (
	opRoot = "root"
	opKey  = "key"
	// ...
)

// 比较操作符常量
const (
	OpLessThan = "<"
	OpEqual    = "=="
	// ...
)

// 错误定义
var (
	ErrEmptyPath   = errors.New("empty path")
	ErrInvalidPath = errors.New("should start with '$' or '@'")
	// ...
)

// 类型定义
type Compiled struct {
	path  string
	steps []step
}
```

## 核心原则

1. **集中定义** - 常量和错误集中在 types.go 中定义
2. **清晰分组** - 使用 const/var 块按功能分组
3. **命名规范** - 私有用小写驼峰，公开用大写驼峰
4. **错误包装** - 使用 %w 保留错误链
5. **添加注释** - 为常量组和重要常量添加注释
6. **避免魔法值** - 所有字面量都应该定义为常量

## 错误示例总结

❌ **避免的写法：**
- 分散定义常量
- 使用下划线或全大写命名
- 在代码中直接使用字符串错误
- 使用 %v 包装错误
- 混合不相关的常量

✅ **推荐的写法：**
- 使用 const/var 块集中定义
- 使用驼峰命名
- 预定义错误变量
- 使用 %w 包装错误
- 按功能分组常量和错误
