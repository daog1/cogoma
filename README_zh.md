# Cogoma

Cogoma 是 Codama IDL 生态系统的完整 Go 语言实现，提供多个包用于解析、处理和从 Solana IDL 文件生成代码。该项目包含与 TypeScript 版本 1.3.4 功能完全对齐的完整 Go 语言实现。

## 项目目标

Cogoma 项目旨在提供 Codama IDL 生态系统的完整 Go 语言实现，实现与 TypeScript 版本 1.3.4 功能的完全对齐，并提供额外的 Go 特定工具。

### 当前状态
- **node_types**: 67/67 (100%) 节点类型的完整实现，包含全面的类型和值系统
- **visitors**: 完整的访问者模式实现，用于节点遍历和操作
- **nodes_from_anchor**: IDL 解析功能，用于将 Anchor IDL 转换为 Codama 节点
- **dynamic_parsers**: Solana 程序分析的动态解析工具
- **dynamic_codecs**: 运行时编码/解码功能
- **renderers_py**: 从 IDL 定义生成 Python 代码
- 实现了与 TypeScript 版本 Codama 完全相同的路径解析函数
- **新增**: 移除了泛型支持以提高代码简洁性和可维护性
- **新增**: 添加了全面的测试覆盖率和文档

### 未来目标
1. 扩展所有包的测试覆盖率
2. 优化大规模 IDL 处理的性能
3. 增强与 Solana Go 生态系统的集成
4. 添加更多代码生成目标（超越 Python 2）
5. 实现高级验证和错误报告

## 包介绍

### node_types
提供完整 Codama IDL 节点类型实现的核心包。

**功能特性：**
- 实现了 67/67 (100%) 节点类型
- 全面的类型和值系统
- 用于复杂节点构建的构建器模式
- JSON 序列化/反序列化
- 验证和错误处理
- 常见操作的便捷函数

**安装：**
```bash
go get github.com/daog1/cogoma/node_types
```

### visitors
用于遍历和操作节点树的访问者模式的实现。

**功能特性：**
- NodePath：路径操作工具
- NodeStack：基于栈的节点遍历
- LinkableDictionary：可链接节点管理
- Visitor Pattern：核心遍历功能
- Pipe：函数组合工具
- RecordLinkables：遍历期间的链接记录

**安装：**
```bash
go get github.com/daog1/cogoma/visitors
```

### nodes_from_anchor
用于将 Anchor IDL 文件转换为 Codama 节点的 IDL 解析功能。

**功能特性：**
- 支持 Anchor IDL v0.0 和 v0.1
- 完整的节点类型转换
- 路径解析和验证
- 支持复杂的 Solana 程序

### dynamic_parsers
用于 Solana 程序分析的动态解析工具。

**功能特性：**
- 运行时程序解析
- 判别器处理
- 类型识别和解析
- Solana 特定优化

### dynamic_codecs
运行时编码和解码功能。

**功能特性：**
- 动态编解码器生成
- 类型安全的编码/解码
- 性能优化
- 错误处理和验证

### renderers_py
从 IDL 定义生成 Python 代码。

**功能特性：**
- 与 Python 兼容的代码生成
- 完整的类型系统支持
- 基于模板的渲染
- 可扩展架构

## 核心功能

### 路径解析函数
实现了与 TypeScript 版本 Codama 完全相同的路径解析函数：
- `GetLastNodeFromPath` - 从路径获取最后一个节点
- `FindFirstNodeFromPath` - 在路径中查找第一个指定类型的节点
- `FindLastNodeFromPath` - 在路径中查找最后一个指定类型的节点
- `FindProgramNodeFromPath` - 在路径中查找程序节点
- `FindInstructionNodeFromPath` - 在路径中查找指令节点
- `GetNodePathUntilLastNode` - 获取到最后一个指定类型节点的路径
- `IsFilledNodePath` - 检查路径是否非空
- `NodePathToStringArray` - 将节点路径转换为字符串数组
- `NodePathToString` - 将节点路径转换为字符串表示

### 节点类型实现
所有 67 种节点类型的完整实现，包括：
- 所有基本类型节点（Number、String、Boolean、Bytes、PublicKey）
- 所有复合类型节点（Struct、Array、Option、Enum、Map、Set、Tuple）
- 所有修饰符类型节点（SizePrefix、HiddenPrefix、PostOffset、PreOffset）
- 所有链接节点（DefinedTypeLink、ProgramLink、AccountLink、PDALink）
- 所有 PDA 相关节点（PDANode、PDASeed 节点）
- 所有上下文值节点（AccountBump、PDASeed、Resolver 值）
- 所有判别器节点（Constant、Field、Size 判别器）
- 所有计数节点（FixedCount、RemainderCount、PrefixedCount）
- 所有值节点（Number、String、Boolean、Bytes、PublicKey、Struct、Array、Enum、Map、Set、Tuple 值）
- 所有枚举变体类型节点（Empty、Struct、Tuple 变体）
- 所有类型和值基础接口

节点类型的文档可以在 [node_types/README.md](node_types/README.md) 中找到

## 快速开始

### 安装

```bash
go get github.com/daog1/cogoma
```

### 基本用法

```go
// 导入主要包
import (
    "github.com/daog1/cogoma/node_types"
    "github.com/daog1/cogoma/visitors"
)

// 创建一个简单的结构体类型
structType := node_types.Struct(
    node_types.U64Field("id"),
    node_types.StringField("name"),
)

// 使用访问者模式进行遍历
counter := &NodeCounter{}
walker := node_types.NewWalker(counter)
err := walker.Walk(structType)
```

### 测试

运行所有包的测试：

```bash
go test ./...
```

运行特定包的测试：

```bash
go test ./node_types/...
go test ./visitors/...
```

## 文档

- [node_types](node_types/README.md) - 核心节点类型实现
- [node_types/README_zh.md](node_types/README_zh.md) - 中文文档
- [visitors](visitors/README.md) - 访问者模式实现
- [nodes_from_anchor](nodes_from_anchor/README.md) - Anchor IDL 解析
- [dynamic_parsers](dynamic_parsers/README.md) - 动态解析工具

## 贡献

我们欢迎贡献！请：

1. 确保所有测试通过：`go test ./...`
2. 遵循 Go 编码规范
3. 为新功能添加测试
4. 根据需要更新文档

## 许可证

MIT
