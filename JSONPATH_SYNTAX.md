# JSONPath 语法文档

## 概述

> JSONPath 是一种用于查询 JSON 数据的表达式语言，类似于 XPath 用于 XML，本文档描述了 JSONPath 的完整语法和使用示例

## 基础符号

| 符号 | 描述 | 示例 |
|------|------|------|
| `$` | 根节点对象，表示整个 JSON 数据 | `$.store.book` |
| `@` | 当前节点对象（用于过滤器内部） | `$[?(@.price < 10)]` |
| `.` | 子节点访问符 | `$.store.book` |
| `..` | 递归搜索，筛选所有符合条件的后代节点 | `$..author` |
| `*` | 通配符，匹配所有节点 | `$.store.*` |
| `[]` | 数组访问或过滤器 | `$[0]`, `$[0,1]` |
| `[start:end]` | 数组切片，区间为 `[start, end)`，不包含 end | `$[0:5]` |
| `[?()]` | 过滤器表达式，筛选满足条件的元素 | `$[?(@.price < 10)]` |

## 数组操作

### 索引访问

```jsonpath
# 单个索引
$.store.book[0]              # 第一本书
$.store.book[-1]             # 最后一本书

# 多个索引
$.store.book[0,2,4]          # 第 1、3、5 本书

# 通配符（所有元素）
$.store.book[*]              # 所有书籍
```

### 数组切片

```jsonpath
# 基本切片
$.store.book[0:3]            # 前 3 本书（索引 0, 1, 2）
$.store.book[2:5]            # 索引 2, 3, 4 的书

# 省略边界
$.store.book[:3]             # 从开始到索引 2
$.store.book[3:]             # 从索引 3 到结束
$.store.book[:]              # 所有元素（等同于 [*]）

# 负索引
$.store.book[-3:]            # 最后 3 本书
$.store.book[:-2]            # 除了最后 2 本的所有书
```

## 递归搜索

```jsonpath
# 递归获取所有 author 字段
$..author                    # 所有层级的 author

# 递归 + 通配符
$..*                         # 所有后代节点

# 递归 + 过滤
$..book[?(@.price < 10)]     # 所有价格小于 10 的书
```

## 过滤器表达式

### 比较操作符

| 操作符 | 描述 | 示例 |
|--------|------|------|
| `==` | 等于 | `$[?(@.price == 10)]` |
| `!=` | 不等于 | `$[?(@.type != "fiction")]` |
| `<` | 小于 | `$[?(@.price < 10)]` |
| `<=` | 小于等于 | `$[?(@.price <= 10)]` |
| `>` | 大于 | `$[?(@.price > 10)]` |
| `>=` | 大于等于 | `$[?(@.price >= 10)]` |
| `=~` | 正则匹配 | `$[?(@.name =~ /foo.*?/i)]` |

### 逻辑操作符

```jsonpath
# 存在性检查
$[?(@.isbn)]                 # 有 isbn 字段的元素

# 比较
$[?(@.price < 10)]           # 价格小于 10
$[?(@.price >= 10)]          # 价格大于等于 10

# 正则表达式
$[?(@.author =~ /.*REES/i)]  # author 匹配正则（不区分大小写）

# 集合操作
$[?(@.type in ["小雨","中到大雨"])]     # type 在指定集合中
$[?(@.type nin ["小雨","中到大雨"])]    # type 不在指定集合中
```

## 函数

### length() - 获取长度

```jsonpath
# 数组长度
$.store.book.length()        # 书籍数量

# 字符串长度
$.store.name.length()        # 名称长度

# 在过滤器中使用
$[?(length(@.title) > 10)]   # 标题长度大于 10
```

### min() / max() - 最小值/最大值

```jsonpath
# 获取数值数组的最小值
$.store.book[*].price.min()

# 获取数值数组的最大值
$.store.book[*].price.max()
```

### count() - 计数

```jsonpath
# 统计数量
count($.store.book[*])       # 书籍总数
count($[?(@.price < 10)])    # 价格小于 10 的数量
```

### match() / search() - 正则匹配

```jsonpath
# match: 完全匹配（隐式 ^pattern$）
$[?(match(@.name, 'REES'))]

# search: 部分匹配
$[?(search(@.name, 'REE'))]
```

## 实际应用示例

### 示例数据

```json
{
  "code": 200,
  "msg": "成功!",
  "data": {
    "yesterday": {
      "date": "13日星期一",
      "high": "高温 23℃",
      "low": "低温 18℃",
      "type": "小雨"
    },
    "city": "杭州",
    "forecast": [
      {
        "date": "14日星期二",
        "high": "24",
        "low": "18",
        "type": "多云"
      },
      {
        "date": "15日星期三",
        "high": "22",
        "low": "19",
        "type": "中到大雨"
      },
      {
        "date": "16日星期四",
        "high": "25",
        "low": "19",
        "type": "多云"
      }
    ]
  }
}
```

### 场景 1：获取数组中所有元素的某个字段

```jsonpath
# 获取所有天气类型
$.data.forecast[*].type
# 结果: ["多云", "中到大雨", "多云"]

# 获取所有最高温度
$.data.forecast[*].high
# 结果: ["24", "22", "25"]
```

### 场景 2：过滤特定条件的元素

```jsonpath
# 获取多云天气的预报
$.data.forecast[?(@.type == "多云")]

# 获取高温超过 23 度的预报
$.data.forecast[?(@.high > "23")]

# 获取包含"雨"的天气
$.data.forecast[?(@.type =~ /.*雨.*/)]
```

### 场景 3：访问数组中的特定元素

```jsonpath
# 第一个预报
$.data.forecast[0]

# 最后一个预报
$.data.forecast[-1]

# 前两个预报
$.data.forecast[0:2]
```

### 场景 4：递归搜索

```jsonpath
# 获取所有 type 字段（包括嵌套的）
$..type
# 结果: ["小雨", "多云", "中到大雨", "多云"]

# 获取所有 date 字段
$..date
```

### 场景 5：处理特殊字符的键名

当键名包含特殊字符（如 `.`, `()`, `*` 等）时：

```json
{
  "data": [
    {
      "count(*)": 123,
      "left(send_address,2)": 456
    }
  ]
}
```

```jsonpath
# 使用方括号和引号
$.["data"][0]["count(*)"]
# 结果: 123

$.["data"][0]["left(send_address,2)"]
# 结果: 456
```

### 场景 6：检查键是否存在

```json
[
  {
    "supplierId": 523,
    "goodsId": 55280465,
    "title": "商品标题"
  }
]
```

```jsonpath
# 检查是否包含 avgUv7D 字段
{$.[?(@.goodsId == 55280465)]}.containsKey('avgUv7D')
# 结果: false

# 检查是否不包含
!{$.[?(@.goodsId == 55280465)]}.containsKey('avgUv7D')
# 结果: true

# 或者使用过滤器
$.[?(@.goodsId == 55280465)].[?(@.avgUv7D)]
# 结果: []（空数组表示不存在）
```

### 场景 7：获取数组长度

```jsonpath
# 直接获取长度
$.data.forecast.length()
# 结果: 3

# 二维数组长度
$.data.forecast[*].length()
```

### 场景 8：正则表达式过滤

```json
{
  "result": {
    "list": [
      {
        "id": 3001,
        "productName": "LV"
      },
      {
        "id": 3002,
        "productName": "Velvet by Graham & Spencer"
      }
    ]
  }
}
```

```jsonpath
# 获取包含 "lv" 的产品（不区分大小写）
{$.result.list[?(@.productName =~ /.*lv.*/i)].id}.size()
# 结果: 2

# 获取不包含 "lv" 的产品
{$.result.list[?(!(@.productName =~ /.*lv.*/i))].id}.size()
# 结果: 0
```

### 场景 9：类型检查

```json
{
  "data": {
    "eh": null,
    "ad": 12345,
    "he": "快使用双节棍",
    "da": ["呜哇", "滴答"]
  }
}
```

```jsonpath
# 检查对象类型
{$.data}.getClass().getName()
# 结果: java.util.LinkedHashMap

# 检查字符串类型
{$.data.he}.getClass().getName()
# 结果: java.lang.String

{$.data.he}.getClass().getSimpleName()
# 结果: String
```

## 高级技巧

### 1. 组合表达式

```jsonpath
# 在用例中引用表达式结果
{$.data.forecast[*].type}[0]     # 获取第一个类型
{$.data.forecast[*].type}[1]     # 获取第二个类型
{$.data.forecast[*].type}[-1]    # 获取最后一个类型
```

### 2. 多条件过滤

```jsonpath
# 价格在 10-20 之间
$[?(@.price >= 10 && @.price <= 20)]

# 类型是多云或小雨
$[?(@.type == "多云" || @.type == "小雨")]
```

### 3. 嵌套路径

```jsonpath
# 获取书籍作者的所有名字
$.store.book[*].author.name

# 递归获取所有价格
$..price
```

## 常见错误和注意事项

### 1. 路径必须以 $ 或 @ 开头

```jsonpath
# ✅ 正确
$.store.book

# ❌ 错误
store.book
```

### 2. 数组索引越界

```jsonpath
# 如果数组只有 3 个元素
$.data[5]                # 会报错：索引越界
```

### 3. 过滤器中的引号

```jsonpath
# ✅ 正确：字符串需要引号
$[?(@.type == "多云")]

# ❌ 错误：缺少引号
$[?(@.type == 多云)]
```

### 4. 正则表达式格式

```jsonpath
# ✅ 正确：使用 /pattern/ 格式
$[?(@.name =~ /.*test.*/i)]

# ❌ 错误：缺少斜杠
$[?(@.name =~ .*test.*)]
```

## 在线测试工具

可以使用以下在线工具验证你的 JSONPath 表达式：

- [JSONPath Online Evaluator](http://jsonpath.herokuapp.com/)
- [JSONPath Finder](https://jsonpathfinder.com/)

## 参考资料

- [JSONPath 规范草案](https://goessner.net/articles/JsonPath/)
- [RFC 9535 - JSONPath](https://www.rfc-editor.org/rfc/rfc9535.html)
