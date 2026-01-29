---
inclusion: always
---

# Go 测试代码规范

在编写 Go 测试代码时，请遵循以下规范

## 1. 使用 testify/assert 断言库

**必须使用 testify 的 assert 和 require 进行断言**

```go
import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ✅ 推荐：使用 assert
func TestExample(t *testing.T) {
	result := calculate(2, 3)
	assert.Equal(t, 5, result)
	assert.NoError(t, err)
	assert.NotNil(t, obj)
}

// ❌ 避免：手动 if 判断
func TestExample(t *testing.T) {
	result := calculate(2, 3)
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}
```

## 2. 表格驱动测试（紧凑格式）

**使用紧凑的表格驱动测试，避免冗余的字段名**

```go
// ✅ 推荐：紧凑格式
func TestCompile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
		errMsg  string
	}{
		{"根节点$", "$.store.book", false, ""},
		{"当前节点@", "@.price", false, ""},
		{"空路径", "", true, "empty path"},
		{"缺少根节点", "store.book", true, "$ or @ should in front of path"},
		{"递归搜索", "$..author", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiled, err := Compile(tt.path)
			
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				assert.Nil(t, compiled)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, compiled)
			}
		})
	}
}

// ❌ 避免：冗余格式
func TestCompile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "根节点$",
			path:    "$.store.book",
			wantErr: false,
			errMsg:  "",
		},
		{
			name:    "当前节点@",
			path:    "@.price",
			wantErr: false,
			errMsg:  "",
		},
		// ... 每个 case 都占用大量行数
	}
}
```

## 3. 简单测试避免 t.Run

**对于简单的多场景测试，直接顺序执行，不需要 t.Run**

```go
// ✅ 推荐：简单测试直接执行
func TestJsonPathLookup(t *testing.T) {
	data := map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"title": "Go编程", "price": 50.0},
			},
		},
	}

	// 场景1：成功查询
	result, err := JsonPathLookup(data, "$.store.book[0].title")
	assert.NoError(t, err)
	assert.Equal(t, "Go编程", result)

	// 场景2：无效路径
	result, err = JsonPathLookup(data, "")
	assert.Error(t, err)
	assert.Nil(t, result)
}

// ❌ 避免：过度使用 t.Run
func TestJsonPathLookup(t *testing.T) {
	data := map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"title": "Go编程", "price": 50.0},
			},
		},
	}

	t.Run("成功查询", func(t *testing.T) {
		result, err := JsonPathLookup(data, "$.store.book[0].title")
		assert.NoError(t, err)
		assert.Equal(t, "Go编程", result)
	})

	t.Run("无效路径", func(t *testing.T) {
		result, err := JsonPathLookup(data, "")
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}
```

## 3. 何时使用 t.Run

**只在以下情况使用 t.Run：**

- ✅ 表格驱动测试（必须用）
- ✅ 复杂的子测试，需要独立的 setup/teardown
- ✅ 需要并行执行的测试（t.Parallel()）
- ❌ 简单的顺序测试场景

## 5. 测试数据准备

**测试数据应该清晰、最小化**

```go
// ✅ 推荐：最小化测试数据
func TestGetKey(t *testing.T) {
	data := map[string]any{
		"name": "张三",
		"age":  30,
	}

	result, err := getKey(data, "name")
	assert.NoError(t, err)
	assert.Equal(t, "张三", result)
}

// ❌ 避免：过度复杂的测试数据
func TestGetKey(t *testing.T) {
	data := map[string]any{
		"name":    "张三",
		"age":     30,
		"address": map[string]any{
			"city":     "北京",
			"district": "朝阳区",
			"street":   "某某街道",
			"zipcode":  "100000",
		},
		"hobbies": []string{"读书", "运动", "旅游"},
		"scores": map[string]int{
			"math":    95,
			"english": 88,
			"chinese": 92,
		},
	}
	// 只测试 name 字段，其他数据都是噪音
}
```

## 6. 断言顺序

**先断言错误，再断言结果**

```go
// ✅ 推荐：先错误后结果
result, err := doSomething()
assert.NoError(t, err)
assert.Equal(t, expected, result)

// ✅ 推荐：错误情况
result, err := doSomething()
assert.Error(t, err)
assert.Contains(t, err.Error(), "expected error message")
assert.Nil(t, result)

// ❌ 避免：顺序混乱
result, err := doSomething()
assert.Equal(t, expected, result)  // 如果有错误，这个断言没意义
assert.NoError(t, err)
```

## 7. require vs assert

**关键断言用 require，普通断言用 assert**

```go
// ✅ 推荐：关键步骤用 require
func TestProcess(t *testing.T) {
	data, err := loadData()
	require.NoError(t, err)  // 失败则停止，后续测试无意义
	require.NotNil(t, data)

	result := process(data)
	assert.Equal(t, expected, result)  // 失败继续执行其他断言
	assert.True(t, result.IsValid())
}

// ❌ 避免：全用 assert 导致 panic
func TestProcess(t *testing.T) {
	data, err := loadData()
	assert.NoError(t, err)  // 失败了继续执行
	assert.NotNil(t, data)  // 失败了继续执行
	
	result := process(data)  // data 是 nil，panic！
}
```

## 8. 测试函数命名

**测试函数名要清晰描述测试内容**

```go
// ✅ 推荐：清晰的命名
func TestCompile(t *testing.T) {}
func TestCompileWithInvalidPath(t *testing.T) {}
func TestGetKeyFromMap(t *testing.T) {}
func TestGetKeyFromSlice(t *testing.T) {}

// ❌ 避免：模糊的命名
func Test1(t *testing.T) {}
func TestFunc(t *testing.T) {}
func TestSomething(t *testing.T) {}
```

## 9. 测试文件组织

**按模块组织测试文件，与源文件对应**

```
accessor.go       -> accessor_test.go
compile.go        -> compile_test.go
filter.go         -> filter_test.go
function.go       -> function_test.go
lookup.go         -> lookup_test.go
parser.go         -> parser_test.go
tokenizer.go      -> tokenizer_test.go
```

**注意：测试文件不会被发布**

- Go 的测试文件（`*_test.go`）默认不会被 `go get` 下载
- 测试文件只在开发和 CI/CD 环境中使用
- 用户使用 `go get` 安装包时，只会下载源代码文件
- 这是 Go 的标准行为，无需额外配置

## 10. 测试覆盖重点

**优先测试以下场景：**

1. **正常路径**：基本功能是否正常工作
2. **边界条件**：空值、nil、空数组、空字符串
3. **错误处理**：各种错误情况是否正确处理
4. **特殊情况**：根据业务逻辑的特殊场景

```go
// ✅ 推荐：覆盖关键场景
func TestGetIdx(t *testing.T) {
	tests := []struct {
		name    string
		arr     []any
		idx     int
		want    any
		wantErr bool
	}{
		{"正常索引", []any{1, 2, 3}, 0, 1, false},
		{"负索引", []any{1, 2, 3}, -1, 3, false},
		{"索引越界", []any{1, 2, 3}, 5, nil, true},
		{"空数组", []any{}, 0, nil, true},
		{"负索引越界", []any{1, 2, 3}, -5, nil, true},
	}
	// ...
}
```

## 11. 避免测试代码重复

**提取公共的测试辅助函数**

```go
// ✅ 推荐：提取辅助函数
func createTestData() map[string]any {
	return map[string]any{
		"store": map[string]any{
			"book": []any{
				map[string]any{"title": "Go编程", "price": 50.0},
				map[string]any{"title": "Python编程", "price": 60.0},
			},
		},
	}
}

func TestLookup1(t *testing.T) {
	data := createTestData()
	// 测试逻辑
}

func TestLookup2(t *testing.T) {
	data := createTestData()
	// 测试逻辑
}
```

## 12. 测试文件头注释

**测试文件也需要添加文件头注释**

```go
/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 18:05:17
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 18:05:17
 * @FilePath: \go-jsonpath\compile_test.go
 * @Description: 编译器模块测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import (
	"testing"
	"github.com/stretchr/testify/assert"
)
```

## 核心原则

1. **紧凑优于冗余** - 表格驱动测试使用紧凑格式
2. **清晰优于复杂** - 测试数据最小化，只包含必要信息
3. **简单优于嵌套** - 简单场景不需要 t.Run
4. **assert 优于手动** - 使用 testify 断言库
5. **覆盖优于数量** - 重点测试关键场景，追求 100% 覆盖率

## 错误示例总结

❌ **避免的写法：**
- 表格驱动测试每个字段都写 `name: "xxx"`
- 简单测试过度使用 t.Run
- 手动 if 判断代替 assert
- 测试数据过于复杂
- 全用 assert 不用 require
- 测试函数命名不清晰

✅ **推荐的写法：**
- 表格驱动测试紧凑格式 `{"name", input, want}`
- 简单测试直接顺序执行
- 使用 assert/require 断言
- 测试数据最小化
- 关键步骤用 require
- 测试函数命名清晰描述功能
