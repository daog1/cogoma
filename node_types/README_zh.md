# node_types 包

该包为 Go 语言提供了现代化的 Codama IDL 节点系统实现。与传统实现相比，该包提供了更好的类型安全性、更高的性能，以及更符合 Go 语言习惯的 API。

## 功能特性


### 1. 构建器模式和便捷函数

流畅的构建器 API 结合便捷函数使得构建复杂的节点层次结构变得简单：

```go
// 使用便捷函数构建类似 SPL Token 的代币账户结构
tokenAccount := nodes.Struct(
    nodes.PublicKeyField("mint"),
    nodes.PublicKeyField("owner"),
    nodes.U64Field("amount"),
    nodes.FieldWithDefault(
        "delegateOption",
        nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ),
    nodes.U8Field("state"),
    nodes.FieldWithDefault(
        "isNative",
        nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ),
)

// 或者使用构建器模式
tokenAccount := nodes.NewStructTypeNodeBuilder().
    AddField("mint", nodes.PublicKey()).
    AddField("owner", nodes.PublicKey()).
    AddField("amount", nodes.U64()).
    AddFieldWithDefault(
        "delegateOption",
        nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ).
    AddField("state", nodes.U8()).
    AddFieldWithDocs(
        "isNative",
        nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8()),
        nodes.Docs{Description: "If this account is associated with the native mint, this field will be set to the equivalent amount of SOL"},
    ).
    Build()
```

### 2. JSON 序列化/反序列化

所有节点都支持 JSON 序列化和反序列化：

```go
// 序列化为 JSON
jsonBytes, err := node.ToJSON()
if err != nil {
    // 处理错误
}

// 从 JSON 反序列化
err = node.FromJSON(jsonBytes)
if err != nil {
    // 处理错误
}
```

### 3. 访问者模式

该包包含完整的访问者模式实现，用于遍历节点树：

```go
// NodeCounter 是一个访问者，用于统计不同节点类型的数量
type NodeCounter struct {
    counts map[nodes.NodeKind]int
}

func (nc *NodeCounter) Visit(node nodes.Node) error {
    if nc.counts == nil {
        nc.counts = make(map[nodes.NodeKind]int)
    }
    nc.counts[node.Kind()]++
    return nil
}

func (nc *NodeCounter) VisitChildren() bool {
    return true
}

// 遍历结构并统计节点
counter := &NodeCounter{}
walker := nodes.NewWalker[nodes.Node](counter)
err := walker.Walk(structType)
```

### 4. 管道转换

支持使用管道进行函数式转换：

```go
// 创建一个改变字节序的转换
endianTransform := func(node nodes.Node) (nodes.Node, error) {
    if numberNode, ok := node.(*nodes.NumberTypeNode); ok {
        if numberNode.Endian == nodes.EndiannessLittleEndian {
            return nodes.NewNumberTypeNode(numberNode.Format, nodes.EndiannessBigEndian), nil
        }
    }
    return node, nil
}

// 创建管道
pipeline := nodes.NewPipeline[nodes.Node]().AddStep(endianTransform)

// 应用转换
transformed, err := pipeline.Execute(original)
```

## 节点类型

该包实现了所有 Codama IDL 节点类型：

- **类型节点**: Number、String、Boolean、Bytes、PublicKey、Struct、Array、Option、Enum、Map、Set、Tuple 等
- **值节点**: Number、String、Boolean、Bytes、PublicKey、Struct、Array、Some、None、Constant、Enum、Map、Set、Tuple 等
- **程序节点**: Root、Program、Account、Instruction、DefinedType、Error、Pda 等
- **支持节点**: Discriminator、Count、Link 等

### 高级功能

- **类型名称解析**: 使用 `GetTypeByName()` 将字符串类型名称转换为节点类型
- **节点注册表**: 工厂模式用于动态节点创建
- **转换管道**: 对节点树进行函数式转换
- **综合验证**: 类型检查和约束验证

## 便捷函数

该包提供了大量的便捷函数来简化常见操作：

### 数值类型

```go
// 所有数值格式都使用小端字节序
u8 := nodes.U8()      // uint8
u16 := nodes.U16()    // uint16
u32 := nodes.U32()    // uint32
u64 := nodes.U64()    // uint64
u128 := nodes.U128()  // uint128

i8 := nodes.I8()      // int8
i16 := nodes.I16()    // int16
i32 := nodes.I32()    // int32
i64 := nodes.I64()    // int64
i128 := nodes.I128()  // int128

f32 := nodes.F32()    // float32
f64 := nodes.F64()    // float64
```

### 其他类型

```go
// 字符串和编码类型
utf8String := nodes.Utf8String()
base58String := nodes.Base58String()

// 其他基本类型
boolean := nodes.Boolean()
bytes := nodes.Bytes()
pubkey := nodes.PublicKey()
```

### 值构造函数

```go
// 数值
zero := nodes.U8Val(0)
maxU32 := nodes.U32Val(4294967295)
pi := nodes.F64Val(3.14159)

// 其他值
name := nodes.StringVal("Alice")
isActive := nodes.BooleanValue(true, nodes.Boolean())
key := nodes.PublicKeyValue("11111111111111111111111111111112", nodes.PublicKey())
```

### 字段构造函数

```go
// 基本字段
id := nodes.U64Field("id")
name := nodes.StringField("name")
owner := nodes.PublicKeyField("owner")
active := nodes.BooleanField("active")

// 带默认值的字段
balance := nodes.FieldWithDefault("balance", nodes.U64(), nodes.U64Val(0))
```

### 复合类型

```go
// 结构体
user := nodes.Struct(
    nodes.U64Field("id"),
    nodes.StringField("name"),
    nodes.PublicKeyField("owner"),
)

// 元组
point := nodes.Tuple(nodes.U32(), nodes.U32())

// 映射和集合
scores := nodes.Map(nodes.StringField("name"), nodes.U32())
tags := nodes.Set(nodes.Utf8String())
```

### 枚举构造函数

```go
// 空变体
none := nodes.EnumEmpty("None")

// 结构体变体
userVariant := nodes.EnumStruct("User",
    nodes.U64Field("id"),
    nodes.StringField("name"),
)

// 元组变体
pointVariant := nodes.EnumTuple("Point", nodes.U32(), nodes.U32())

// 完整枚举
status := nodes.Enum(none, userVariant, pointVariant)
```

### 常量和判别器

```go
// 常量
magic := nodes.ConstBytes([]byte{1, 2, 3, 4})
version := nodes.ConstU8(1)

// 判别器
fieldDisc := nodes.FieldDisc("type", []byte{0})
```

## 安装

```bash
go get github.com/daog1/cogoma/node_types
```

## 使用方法

```go
import "github.com/daog1/cogoma/node_types"

// 使用便捷函数创建简单的结构体类型
structType := nodes.Struct(
    nodes.U64Field("id"),
    nodes.StringField("name"),
)

// 或者使用构建器模式
structType := nodes.NewStructTypeNodeBuilder().
    AddField("id", nodes.U64()).
    AddField("name", nodes.Utf8String()).
    Build()

// 验证节点
err := structType.Validate()
if err != nil {
    // 处理验证错误
}

// 序列化为 JSON
jsonData, err := structType.ToJSON()
if err != nil {
    // 处理序列化错误
}
```

### 便捷函数

该包为常见操作提供了大量的便捷函数：

```go
// 类型构造函数
u64Type := nodes.U64()
stringType := nodes.Utf8String()
pubkeyType := nodes.PublicKey()

// 值构造函数
idValue := nodes.U64Val(123)
nameValue := nodes.StringVal("example")
pubkeyValue := nodes.PublicKeyValue("11111111111111111111111111111112", pubkeyType)

// 字段构造函数
idField := nodes.U64Field("id")
nameField := nodes.StringField("name")
ownerField := nodes.PublicKeyField("owner")

// 结构体构造函数
userStruct := nodes.Struct(idField, nameField, ownerField)
```

## 测试

该包包含全面的测试覆盖率，并提供了演示所有主要功能示例。

运行测试：

```bash
go test ./...
```

运行带覆盖率的测试：

```bash
go test -cover ./...
```

运行特定的测试示例：

```bash
go test -run TestBasicTypeNodes
```

## 示例

请查看 `example_test.go` 以获取全面的示例，演示：

- 基本类型和值节点创建
- 复杂结构体构建
- 构建器模式使用
- 访问者模式实现
- JSON 序列化/反序列化
- 验证场景
- 转换管道

## 贡献

欢迎贡献！请确保：

1. 所有测试通过：`go test ./...`
2. 代码遵循 Go 语言约定
3. 新功能包含全面的测试
4. API 更改时更新文档

## 要求

- Go 1.24.7 或更高版本
- 依赖项通过 `go.mod` 管理

## 许可证

MIT