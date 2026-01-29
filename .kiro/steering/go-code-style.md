---
inclusion: always
---

# Go 代码优化规则

在编写和优化 Go 代码时，请遵循以下规则：

## 1. Early Return 原则

**优先使用 Early Return，避免 else 分支**

```go
// ✅ 推荐：Early Return
func process(data *Data) error {
    if data == nil {
        return errors.New("data is nil")
    }

    if data.IsValid() {
        // 处理有效数据
        return nil
    }

    // 处理无效数据
    return errors.New("invalid data")
}

// ❌ 避免：使用 else
func process(data *Data) error {
    if data == nil {
        return errors.New("data is nil")
    } else {
        if data.IsValid() {
            // 处理有效数据
            return nil
        } else {
            // 处理无效数据
            return errors.New("invalid data")
        }
    }
}
```

## 2. 减少嵌套层级

**保持代码扁平化，优先处理错误和边界条件**

```go
// ✅ 推荐：扁平化
func upsert(id int) error {
    existing, err := findByID(id)
    if err != nil && err != ErrNotFound {
        return fmt.Errorf("查询失败: %w", err)
    }

    if existing != nil {
        // 更新逻辑
        return update(existing)
    }

    // 插入逻辑
    return insert(id)
}

// ❌ 避免：深层嵌套
func upsert(id int) error {
    existing, err := findByID(id)
    if err == nil || err == ErrNotFound {
        if existing != nil {
            // 更新逻辑
            return update(existing)
        } else {
            // 插入逻辑
            return insert(id)
        }
    } else {
        return fmt.Errorf("查询失败: %w", err)
    }
}
```

## 3. 单一职责原则

**复杂逻辑提取为独立方法，每个方法只做一件事**

```go
// ✅ 推荐：提取独立方法
func saveAll(items []Item) error {
    for _, item := range items {
        if err := upsertItem(item); err != nil {
            log.Errorf("保存失败: %v", err)
            continue
        }
    }
    return nil
}

func upsertItem(item Item) error {
    existing, err := findItem(item.ID)
    if err != nil && err != ErrNotFound {
        return fmt.Errorf("查询失败: %w", err)
    }

    if existing != nil {
        return updateItem(existing, item)
    }

    return insertItem(item)
}

// ❌ 避免：所有逻辑堆在一起
func saveAll(items []Item) error {
    for _, item := range items {
        existing, err := findItem(item.ID)
        if err != nil && err != ErrNotFound {
            log.Errorf("查询失败: %v", err)
            continue
        }

        if existing != nil {
            // 大量更新逻辑...
        } else {
            // 大量插入逻辑...
        }
    }
    return nil
}
```

## 4. 错误处理一致性

**使用 `%w` 包装错误，保留错误链**

```go
// ✅ 推荐：使用 %w 包装错误
if err != nil {
    return fmt.Errorf("操作失败: %w", err)
}

// ❌ 避免：使用 %v 丢失错误链
if err != nil {
    return fmt.Errorf("操作失败: %v", err)
}

// ✅ 推荐：循环中记录错误并继续
for _, item := range items {
    if err := process(item); err != nil {
        log.Errorf("处理失败: %v", err)
        continue  // 继续处理其他项
    }
}
```

## 5. 使用现代 Go 特性

**使用 Go 1.18+ 的新特性**

```go
// ✅ 推荐：使用 any 替代 interface{}
func marshal(data any) ([]byte, error) {
    return json.Marshal(data)
}

// ❌ 避免：使用旧的 interface{}
func marshal(data interface{}) ([]byte, error) {
    return json.Marshal(data)
}

// ✅ 推荐：命名返回值 + defer
func getID(ctx context.Context) (id string, err error) {
    defer func() {
        if err == nil && id != "" {
            cache.Set(id)
        }
    }()

    return fetchID(ctx)
}
```

## 6. 代码组织顺序

**按照固定顺序组织代码逻辑**

```go
func process(data *Data) error {
    // 1. 参数验证
    if data == nil {
        return errors.New("data is nil")
    }

    // 2. 边界条件
    if data.IsEmpty() {
        return nil
    }

    // 3. 获取依赖数据
    config, err := getConfig()
    if err != nil {
        return fmt.Errorf("获取配置失败: %w", err)
    }

    // 4. 主逻辑
    result := doWork(data, config)

    // 5. 保存结果
    return save(result)
}
```

## 7. defer 使用场景

**合理使用 defer 处理清理和副作用**

### 7.1 命名返回值 + defer 自动捕获

```go
// ✅ 推荐：使用命名返回值，defer 自动捕获所有返回路径的值
func fetchData(ctx context.Context, id string) (result string, err error) {
    defer func() {
        // defer 会自动捕获任何 return 路径的 result 值
        if err == nil && result != "" {
            cache.Set(id, result)  // 副作用：缓存结果
            log.Info("cached result for", id)
        }
    }()

    // 场景1：从缓存获取
    if cached := cache.Get(id); cached != "" {
        return cached, nil  // defer 自动捕获
    }

    // 场景2：从数据库获取
    data, err := db.Query(id)
    if err != nil {
        return "", fmt.Errorf("查询失败: %w", err)
    }
    if data != nil {
        return data.Value, nil  // defer 自动捕获
    }

    // 场景3：从 API 获取
    apiData, err := api.Fetch(id)
    if err != nil {
        return "", fmt.Errorf("API 调用失败: %w", err)
    }
    return apiData, nil  // defer 自动捕获
}

// ❌ 避免：手动在每个 return 前设置变量（defer 失去意义）
func fetchData(ctx context.Context, id string) (string, error) {
    var result string
    defer func() {
        if result != "" {
            cache.Set(id, result)
        }
    }()

    if cached := cache.Get(id); cached != "" {
        result = cached  // ❌ 手动设置
        return cached, nil
    }

    data, err := db.Query(id)
    if err != nil {
        return "", err
    }
    if data != nil {
        result = data.Value  // ❌ 手动设置
        return data.Value, nil
    }

    apiData, err := api.Fetch(id)
    if err != nil {
        return "", err
    }
    result = apiData  // ❌ 手动设置
    return apiData, nil
}
```

### 7.2 defer 清理资源

```go
// ✅ 推荐：defer 清理资源
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // 确保文件关闭

    return process(f)
}

// ✅ 推荐：defer 释放锁
func updateCounter(key string) error {
    mu.Lock()
    defer mu.Unlock()  // 确保锁释放

    counter[key]++
    return save(counter)
}
```

### 7.3 defer 修改返回值

```go
// ✅ 推荐：defer 可以修改命名返回值
func divide(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
    }()

    return a / b, nil
}

// ✅ 推荐：defer 记录函数执行时间
func slowOperation() (err error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        log.Infof("操作耗时: %v, 错误: %v", duration, err)
    }()

    return doWork()
}
```

### 7.4 defer 消除重复代码（仅在有多个 return 分支时）

```go
// ✅ 推荐：有多个 return 分支时，使用 defer 消除重复
func processWithValidation(id string, data any) error {
    record := &Record{ID: id}
    
    defer func() {
        collector.Add(record)  // 无论哪个分支都会执行
    }()
    
    if data == nil {
        return errors.New("data is nil")  // 分支1
    }
    
    if !isValid(data) {
        return errors.New("invalid data")  // 分支2
    }
    
    bytes, err := json.Marshal(data)
    if err != nil {
        return fmt.Errorf("marshal failed: %w", err)  // 分支3
    }
    
    record.Detail = string(bytes)
    return nil  // 分支4
}

// ✅ 推荐：只有一个执行路径时，顺序执行更清晰
func collectData(id string, apiResponse any) {
    data := &Data{
        ID:        id,
        Timestamp: time.Now(),
    }
    
    // 序列化响应（nil 也能序列化）
    bytes, err := json.Marshal(apiResponse)
    if err == nil {
        data.Detail = string(bytes)
    }
    
    collector.Add(data)  // 统一在最后执行
}

// ❌ 避免：为了用 defer 而强行制造分支
func collectData(id string, apiResponse any) {
    data := &Data{
        ID:        id,
        Timestamp: time.Now(),
    }
    
    defer func() {
        collector.Add(data)
    }()
    
    if apiResponse == nil {
        return  // ❌ 不必要的分支
    }
    
    bytes, err := json.Marshal(apiResponse)
    if err == nil {
        data.Detail = string(bytes)
    }
}
```

**关键点：**

- 使用**命名返回值**时，defer 可以自动捕获所有 return 路径的值
- 避免在每个 return 前手动设置变量，这样 defer 就失去了意义
- defer 特别适合：资源清理、副作用处理（缓存、日志）、错误恢复
- defer 中可以读取和修改命名返回值

**何时使用 defer：**
- ✅ **多个 return 分支**，需要在每个分支都执行相同操作
- ✅ **资源清理**（文件、锁、连接）
- ✅ **命名返回值 + 副作用**（缓存、日志、监控）
- ❌ **只有一个执行路径**，顺序执行更清晰
- ❌ **为了用 defer 而强行制造分支**

## 8. 循环中的错误处理

**根据业务需求选择合适的错误处理策略**

```go
// ✅ 场景1：记录错误但继续处理（批量操作）
func batchProcess(items []Item) error {
    for _, item := range items {
        if err := process(item); err != nil {
            log.Errorf("处理失败: %v", err)
            continue  // 继续处理其他项
        }
    }
    return nil
}

// ✅ 场景2：遇到错误立即返回（关键操作）
func criticalProcess(items []Item) error {
    for _, item := range items {
        if err := process(item); err != nil {
            return fmt.Errorf("处理失败: %w", err)
        }
    }
    return nil
}
```

## 核心原则

1. **扁平优于嵌套** - 使用 Early Return 减少嵌套
2. **清晰优于简洁** - 提取方法让意图更明确
3. **一致优于灵活** - 统一的错误处理和代码风格
4. **现代优于传统** - 使用新版本 Go 的特性
5. **实用优于完美** - 根据实际场景选择合适的方案
