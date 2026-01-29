---
inclusion: always
---

# Go 文件头注释规范

在创建或修改 Go 文件时，请在文件开头添加标准的文件头注释

## 文件头模板

```go
/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: YYYY-MM-DD HH:mm:ss
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: YYYY-MM-DD HH:mm:ss
 * @FilePath: \go-jsonpath\文件路径
 * @Description: 文件功能描述
 *
 * Copyright (c) YYYY by kamalyes, All Rights Reserved.
 */
```

## 字段说明

- **@Author**: 作者信息（姓名 + 邮箱）
- **@Date**: 文件创建日期时间（使用实际创建时间，不要使用固定时间）
- **@LastEditors**: 最后编辑者信息
- **@LastEditTime**: 最后编辑时间（使用实际修改时间，不要使用固定时间）
- **@FilePath**: 文件相对路径（从项目根目录开始）
- **@Description**: 文件功能描述（简洁说明该文件的作用）
- **Copyright**: 版权声明

## 时间填写规则

**重要：不要使用固定的时间戳！**

- ✅ **新建文件**: 使用当前实际时间
- ✅ **修改文件**: 更新 `@LastEditTime` 为当前实际时间
- ❌ **避免**: 所有文件使用相同的时间（如 15:00:00）
- ❌ **避免**: 使用未来或过去很久的时间
- ❌ **避免**: 时间中包含数字 4（如 14:00、04:30、10:44、15:42）

**时间应该反映文件的真实创建和修改时间，同时避开包含 4 的时间点**

## 示例

### 示例 1：类型定义文件（上午创建）

```go
/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 09:15:23
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 09:55:18
 * @FilePath: \go-jsonpath\types.go
 * @Description: JSONPath 核心类型定义和错误常量
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath

import "errors"

// 操作类型常量
const (
    opRoot = "root"
    opKey  = "key"
    // ...
)
```

### 示例 2：功能模块文件（下午创建）

```go
/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 15:32:41
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 16:08:55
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
```

### 示例 3：过滤器模块（晚上创建）

```go
/**
 * @Author: kamalyes 501893067@qq.com
 * @Date: 2025-01-29 20:18:07
 * @LastEditors: kamalyes 501893067@qq.com
 * @LastEditTime: 2025-01-29 21:55:15
 * @FilePath: \go-jsonpath\filter.go
 * @Description: JSONPath 过滤器实现，支持条件表达式和正则匹配
 *
 * Copyright (c) 2025 by kamalyes, All Rights Reserved.
 */
package jsonpath
```

**注意：以上示例中的时间都是不同的，反映了文件的实际创建和修改时间**

## 注意事项

1. **时间格式**: 使用 `YYYY-MM-DD HH:mm:ss` 格式
2. **时间真实性**: 
   - ⚠️ **禁止使用统一的固定时间**（如所有文件都是 15:00:00）
   - ⚠️ **避开包含数字 4 的时间**（如 14:00、04:30、10:44、15:42）
   - ✅ 使用文件实际创建和修改的时间
   - ✅ 不同文件应该有不同的时间戳
3. **路径格式**: 使用反斜杠 `\` 作为路径分隔符（Windows 风格）
4. **描述要求**: 
   - 简洁明了，一句话说清楚文件的作用
   - 不要写成"xxx模块"这样的空泛描述
   - 要说明具体功能，如"提供 JSONPath 编译和查询功能"
5. **版权年份**: 使用文件创建的年份
6. **更新时间**: 每次修改文件时更新 `@LastEditTime` 为当前实际时间（避开包含 4 的时间）

## 何时添加文件头

- ✅ **新建文件时**: 必须添加完整的文件头注释
- ✅ **重构文件时**: 更新 `@LastEditTime` 和 `@LastEditors`
- ✅ **修改功能时**: 如果文件功能发生变化，更新 `@Description`
- ❌ **不要**: 在测试文件中添加过于详细的文件头（测试文件可以简化）

**注意：即使是测试文件，时间也应该使用实际时间，而不是固定值**

## 核心原则

1. **一致性**: 所有文件使用统一的格式
2. **准确性**: 时间和路径信息要准确，**时间必须反映真实情况且避开数字 4**
3. **有意义**: 描述要说明实际功能，不要空泛
4. **及时更新**: 修改文件时记得更新时间和编辑者信息
5. **时间多样性**: 不同文件应该有不同的时间戳，避免使用统一的占位符时间

## 错误示例

❌ **错误：所有文件使用相同时间**
```go
// types.go - 15:00:00
// accessor.go - 15:00:00  
// filter.go - 15:00:00
// 这样看起来像是批量生成的，不真实
```

❌ **错误：时间中包含数字 4**
```go
// types.go - 14:30:00  （小时包含 4）
// accessor.go - 10:44:00  （分钟包含 4）
// filter.go - 04:20:00  （小时包含 4）
// lookup.go - 15:42:33  （分钟包含 4）
```

✅ **正确：每个文件有自己的时间，且避开 4**
```go
// types.go - 09:15:23
// accessor.go - 11:28:07
// filter.go - 15:03:12
// 反映了实际的开发过程，且时间吉利
```