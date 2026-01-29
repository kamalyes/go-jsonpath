# Go 函数注释规范

在编写 Go 代码时，请遵循以下函数注释规范：

## 1. 公开函数必须添加注释

**所有导出的（首字母大写）函数都必须添加注释**

```go
// ✅ 推荐：公开函数有注释
// ProcessUserData 处理用户数据并返回处理结果
func ProcessUserData(data *UserData) (*Result, error) {
    // ...
}

// ❌ 避免：公开函数缺少注释
func ProcessUserData(data *UserData) (*Result, error) {
    // ...
}
```

## 2. 私有辅助函数也应添加注释

**拆分出来的私有方法应该添加简洁的注释说明其职责**

```go
// ✅ 推荐：私有方法有注释
// getZoneIDFromPrimaryDomain 从主域名获取 ZoneID（子域名复用主域名的 Zone）
func (l *Logic) getZoneIDFromPrimaryDomain(ctx context.Context, primaryDomainID int64) (string, error) {
    // ...
}

// validateUserInput 验证用户输入的合法性
func (l *Logic) validateUserInput(input string) error {
    // ...
}

// ❌ 避免：私有方法缺少注释
func (l *Logic) getZoneIDFromPrimaryDomain(ctx context.Context, primaryDomainID int64) (string, error) {
    // ...
}
```

## 3. 注释格式规范

**注释应该以函数名开头，简洁描述功能**

```go
// ✅ 推荐：以函数名开头
// FetchUserByID 根据用户 ID 获取用户信息
func FetchUserByID(id int64) (*User, error) {
    // ...
}

// calculateTotalPrice 计算订单总价（含税）
func (s *Service) calculateTotalPrice(items []Item) float64 {
    // ...
}

// ❌ 避免：不以函数名开头
// 根据用户 ID 获取用户信息
func FetchUserByID(id int64) (*User, error) {
    // ...
}
```

## 4. 复杂逻辑添加详细说明

**对于复杂的业务逻辑，可以添加多行注释**

```go
// ✅ 推荐：复杂逻辑有详细说明
// SyncDomainRecords 同步域名 DNS 记录到 Cloudflare
//
// 处理流程：
// 1. 子域名复用主域名的 ZoneID
// 2. 主域名使用自身配置的 ZoneID
// 3. 如果都没有，则从 Cloudflare API 查询
//
// 注意：子域名必须先配置主域名
func (l *Logic) SyncDomainRecords(ctx context.Context, domain string) error {
    // ...
}

// ✅ 推荐：说明参数和返回值
// BatchUpdateUsers 批量更新用户信息
//
// 参数：
//   - users: 待更新的用户列表
//   - updateFields: 需要更新的字段名
//
// 返回：
//   - 成功更新的用户数量
//   - 第一个遇到的错误（如果有）
func BatchUpdateUsers(users []*User, updateFields []string) (int, error) {
    // ...
}
```

## 5. 特殊情况说明

**对于有特殊行为的函数，应该在注释中说明**

```go
// ✅ 推荐：说明特殊行为
// ProcessItems 批量处理数据项
// 注意：遇到错误会记录日志但继续处理其他项，不会中断
func ProcessItems(items []Item) error {
    for _, item := range items {
        if err := process(item); err != nil {
            log.Errorf("处理失败: %v", err)
            continue
        }
    }
    return nil
}

// SaveWithRetry 保存数据，失败时自动重试 3 次
// 每次重试间隔 1 秒
func SaveWithRetry(data *Data) error {
    // ...
}
```

## 6. 废弃函数标记

**对于即将废弃的函数，使用 Deprecated 标记**

```go
// ✅ 推荐：标记废弃函数
// GetUserInfo 获取用户信息
// Deprecated: 使用 FetchUserByID 替代
func GetUserInfo(id int64) (*User, error) {
    return FetchUserByID(id)
}
```

## 核心原则

1. **公开必注释** - 所有导出函数必须有注释
2. **私有也注释** - 拆分的辅助方法也应该注释
3. **以名开头** - 注释以函数名开头
4. **简洁明了** - 一句话说清楚功能
5. **复杂详述** - 复杂逻辑添加详细说明
6. **特殊标注** - 特殊行为要在注释中说明

## 注释模板

```go
// 简单函数
// FunctionName 简短描述功能
func FunctionName() {}

// 复杂函数
// FunctionName 简短描述功能
//
// 详细说明：
// - 要点1
// - 要点2
//
// 注意：特殊情况说明
func FunctionName() {}

// 方法
// methodName 简短描述功能（说明在什么场景下使用）
func (r *Receiver) methodName() {}
```
