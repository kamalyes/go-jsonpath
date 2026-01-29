---
inclusion: always
---

# Go 性能测试（Benchmark）规范

在编写 Go 性能测试时，请遵循以下规范

## 1. 基本格式

**性能测试函数以 Benchmark 开头，参数为 *testing.B**

```go
// ✅ 推荐：标准性能测试
func BenchmarkCompile(b *testing.B) {
	path := "$.store.book[0].title"
	for i := 0; i < b.N; i++ {
		_, _ = Compile(path)
	}
}

// ❌ 避免：错误的函数签名
func BenchmarkCompile(t *testing.T) {  // 错误：应该是 *testing.B
	// ...
}
```

## 2. 重置计时器

**在准备数据后重置计时器，只测量核心逻辑**

```go
// ✅ 推荐：重置计时器
func BenchmarkLookup(b *testing.B) {
	data := createLargeTestData()  // 准备数据
	c, _ := Compile("$.store.book[*].price")
	
	b.ResetTimer()  // 重置计时器，不计入准备时间
	for i := 0; i < b.N; i++ {
		_, _ = c.Lookup(data)
	}
}

// ❌ 避免：不重置计时器
func BenchmarkLookup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data := createLargeTestData()  // 每次都创建，影响测试结果
		c, _ := Compile("$.store.book[*].price")
		_, _ = c.Lookup(data)
	}
}
```

## 3. 子基准测试

**使用 b.Run 组织多个相关的性能测试**

```go
// ✅ 推荐：使用子基准测试
func BenchmarkCompile(b *testing.B) {
	tests := []struct {
		name string
		path string
	}{
		{"简单路径", "$.store.book"},
		{"数组索引", "$.store.book[0]"},
		{"过滤器", "$.store.book[?(@.price < 10)]"},
		{"递归搜索", "$..author"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = Compile(tt.path)
			}
		})
	}
}
```

## 4. 避免编译器优化

**使用全局变量或 b.StopTimer() 避免编译器优化掉测试代码**

```go
// 全局变量，防止编译器优化
var (
	benchResult any
	benchError  error
)

// ✅ 推荐：将结果赋值给全局变量
func BenchmarkLookup(b *testing.B) {
	data := createTestData()
	c, _ := Compile("$.store.book[0].title")
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResult, benchError = c.Lookup(data)
	}
}

// ❌ 避免：忽略返回值（可能被优化掉）
func BenchmarkLookup(b *testing.B) {
	data := createTestData()
	c, _ := Compile("$.store.book[0].title")
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Lookup(data)  // 可能被编译器优化掉
	}
}
```

## 5. 内存分配测试

**使用 b.ReportAllocs() 报告内存分配情况**

```go
// ✅ 推荐：报告内存分配
func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()  // 报告每次操作的内存分配
	
	path := "$.store.book[0].title"
	for i := 0; i < b.N; i++ {
		_, _ = Compile(path)
	}
}
```

## 6. 并行基准测试

**使用 b.RunParallel 测试并发性能**

```go
// ✅ 推荐：并行基准测试
func BenchmarkLookupParallel(b *testing.B) {
	data := createTestData()
	c, _ := Compile("$.store.book[0].title")
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			benchResult, benchError = c.Lookup(data)
		}
	})
}
```

## 7. 测试数据规模

**测试不同数据规模的性能**

```go
// ✅ 推荐：测试不同数据规模
func BenchmarkLookupDataSize(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000}
	
	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			data := createDataWithSize(size)
			c, _ := Compile("$.store.book[*].price")
			
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = c.Lookup(data)
			}
		})
	}
}
```

## 8. 性能测试文件组织

**性能测试放在独立的 _bench_test.go 文件中**

```
compile_test.go       -> 功能测试
compile_bench_test.go -> 性能测试

accessor_test.go       -> 功能测试
accessor_bench_test.go -> 性能测试
```

**注意：测试文件不会被 go get 下载**

Go 的测试文件（`*_test.go`）默认不会被 `go get` 或 `go install` 包含在发布包中。这是 Go 的标准行为，无需额外配置。

如果需要明确排除某些文件，可以在 `.gitattributes` 中配置：

```
*_test.go export-ignore
*_bench_test.go export-ignore
```

## 9. 性能测试命名

**清晰描述测试的操作和场景**

```go
// ✅ 推荐：清晰的命名
func BenchmarkCompileSimplePatiption: 编译器模块性能测试
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "testing"

var (
	benchResult any
	benchError  error
)
```

## 11. 运行性能测试

**使用正确的命令运行性能测试**

```bash
# 运行所有性能测试
go test -bench=. -benchmem

# 运行特定性能测试
go test -bench=BenchmarkCompile -benchmem

# 运行多次取平均值
go test -bench=. -benchmem -count=5

# 指定运行时间
go test -bench=. -benchmem -benchtime=10s

# 生成 CPU profile
go test -bench=. -cpuprofile=cpu.prof

# 生成内存 profile
go test -bench=. -memprofile=mem.prof
```

## 12. 性能测试示例

### 示例 1：基本性能测试

```go
func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()
	path := "$.store.book[0].title"
	
	for i := 0; i < b.N; i++ {
		benchResult, benchError = Compile(path)
	}
}
```

### 示例 2：子基准测试

```go
func BenchmarkLookup(b *testing.B) {
	data := createBookstoreData()
	
	tests := []struct {
		name string
		path string
	}{
		{"简单路径", "$.store.book[0].title"},
		{"数组切片", "$.store.book[0:2].price"},
		{"过滤器", "$.store.book[?(@.price < 10)]"},
		{"递归搜索", "$..price"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			c, _ := Compile(tt.path)
			
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResult, benchError = c.Lookup(data)
			}
		})
	}
}
```

### 示例 3：并行性能测试

```go
func BenchmarkLookupParallel(b *testing.B) {
	b.ReportAllocs()
	data := createBookstoreData()
	c, _ := Compile("$.store.book[*].price")
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			benchResult, benchError = c.Lookup(data)
		}
	})
}
```

## 核心原则

1. **准确性** - 重置计时器，只测量核心逻辑
2. **可重复** - 避免编译器优化，使用全局变量
3. **全面性** - 测试不同场景和数据规模
4. **清晰性** - 使用子基准测试组织相关测试
5. **实用性** - 报告内存分配，关注实际性能

## 错误示例总结

❌ **避免的写法：**
- 不重置计时器
- 忽略返回值（被编译器优化）
- 在循环内准备测试数据
- 不报告内存分配
- 性能测试命名不清晰

✅ **推荐的写法：**
- 准备数据后重置计时器
- 将结果赋值给全局变量
- 使用 b.ReportAllocs()
- 使用子基准测试
- 清晰的测试命名
