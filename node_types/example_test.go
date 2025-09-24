package node_types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBasicTypeNodes demonstrates basic type node creation and validation
func TestBasicTypeNodes(t *testing.T) {
	t.Run("NumberTypeNode", func(t *testing.T) {
		// Create a u32 number type
		numberType := NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)

		// Validate the node
		err := numberType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindNumberType, numberType.Kind())
		assert.Equal(t, NumberFormatU32, numberType.Format)
		assert.Equal(t, EndiannessLittleEndian, numberType.Endian)

		typeInfo := numberType.GetTypeInfo()
		assert.True(t, typeInfo.IsSized)
		assert.Equal(t, 4, *typeInfo.Size) // u32 is 4 bytes

		// Test JSON serialization
		jsonData, err := numberType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "numberTypeNode", data["kind"])
		assert.Equal(t, "u32", data["format"])
		assert.Equal(t, "le", data["endian"])
	})

	t.Run("StringTypeNode", func(t *testing.T) {
		// Create a UTF-8 string type
		stringType := NewStringTypeNode(BytesEncodingUtf8)

		// Validate the node
		err := stringType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindStringType, stringType.Kind())
		assert.Equal(t, BytesEncodingUtf8, stringType.Encoding)

		typeInfo := stringType.GetTypeInfo()
		assert.False(t, typeInfo.IsSized) // strings are variable size

		// Test JSON serialization
		jsonData, err := stringType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "stringTypeNode", data["kind"])
		assert.Equal(t, "utf8", data["encoding"])
	})

	t.Run("PublicKeyTypeNode", func(t *testing.T) {
		// Create a public key type
		pubkeyType := NewPublicKeyTypeNode()

		// Validate the node
		err := pubkeyType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindPublicKeyType, pubkeyType.Kind())

		typeInfo := pubkeyType.GetTypeInfo()
		assert.True(t, typeInfo.IsSized)
		assert.Equal(t, 32, *typeInfo.Size) // Solana public keys are 32 bytes

		// Test JSON serialization
		jsonData, err := pubkeyType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "publicKeyTypeNode", data["kind"])
	})
}

// TestValueNodes demonstrates value node creation and validation
func TestValueNodes(t *testing.T) {
	t.Run("NumberValueNode", func(t *testing.T) {
		// Create type and value
		numberType := U32()
		numberValue := NewNumberValueNode(42.0, numberType)

		// Validate
		err := numberValue.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindNumberValue, numberValue.Kind())
		assert.Equal(t, 42.0, numberValue.GetValue())
		assert.Equal(t, numberType, numberValue.GetValueType())

		// Test JSON serialization
		jsonData, err := numberValue.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "numberValueNode", data["kind"])
		assert.Equal(t, 42.0, data["number"])
	})

	t.Run("StringValueNode", func(t *testing.T) {
		// Create type and value
		stringType := Utf8String()
		stringValue := NewStringValueNode("hello world", stringType)

		// Validate
		err := stringValue.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindStringValue, stringValue.Kind())
		assert.Equal(t, "hello world", stringValue.GetValue())
		assert.Equal(t, stringType, stringValue.GetValueType())

		// Test JSON serialization
		jsonData, err := stringValue.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "stringValueNode", data["kind"])
		assert.Equal(t, "hello world", data["string"])
	})

	t.Run("PublicKeyValueNode", func(t *testing.T) {
		// Create type and value
		pubkeyType := PublicKey()
		pubkeyValue := NewPublicKeyValueNode("11111111111111111111111111111112", pubkeyType)

		// Validate
		err := pubkeyValue.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindPublicKeyValue, pubkeyValue.Kind())
		assert.Equal(t, "11111111111111111111111111111112", pubkeyValue.GetValue())
		assert.Equal(t, pubkeyType, pubkeyValue.GetValueType())

		// Test JSON serialization
		jsonData, err := pubkeyValue.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "publicKeyValueNode", data["kind"])
		assert.Equal(t, "11111111111111111111111111111112", data["publicKey"])
	})
}

// TestStructTypeNode demonstrates struct type creation
func TestStructTypeNode(t *testing.T) {
			t.Run("SimpleStruct", func(t *testing.T) {
				// Create struct type using builder
				structType := NewStructTypeNodeBuilder().
					AddField("id", U64()).
					AddField("name", Utf8String()).
					AddField("active", Boolean()).
					Build()
		// Validate
		err := structType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindStructType, structType.Kind())
		assert.Len(t, structType.Fields, 3)

		// Check field by name
		field := structType.GetFieldByName("name")
		require.NotNil(t, field)
		assert.Equal(t, "name", field.Name)

		// Test JSON serialization
		jsonData, err := structType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "structTypeNode", data["kind"])
		assert.NotNil(t, data["fields"])
	})

	t.Run("StructWithDefaults", func(t *testing.T) {
		// Create field with default value
		defaultValue := NumberValue(100, U64())
		// Create struct using builder
		structType := NewStructTypeNodeBuilder().
			AddFieldWithDefault(
				"balance",
				U64(),
				defaultValue,
				DefaultValueStrategyOptional,
			).
				AddField("owner", PublicKey()).
							Build()
			
						// Validate
						err := structType.Validate()
								require.NoError(t, err)
						
								// Check default value
								field := structType.GetFieldByName("balance")
								require.NotNil(t, field)
								assert.NotNil(t, field.DefaultValue)
								assert.Equal(t, DefaultValueStrategyOptional, *field.DefaultValueStrategy)	})
}

// TestArrayTypeNode demonstrates array type creation
func TestArrayTypeNode(t *testing.T) {
	t.Run("FixedSizeArray", func(t *testing.T) {
		// Create array of 10 u32s
		itemType := U32()
		count := NewFixedCountNode(10)
		arrayType := NewArrayTypeNode(itemType, count)

		// Validate
		err := arrayType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindArrayType, arrayType.Kind())
		assert.Equal(t, itemType, arrayType.Item)
		assert.Equal(t, count, arrayType.Count)

		// Check size calculation (10 * 4 bytes = 40 bytes)
		typeInfo := arrayType.GetTypeInfo()
		assert.True(t, typeInfo.IsSized)
		assert.Equal(t, 40, *typeInfo.Size)

		// Test JSON serialization
		jsonData, err := arrayType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "arrayTypeNode", data["kind"])
		assert.NotNil(t, data["item"])
		assert.NotNil(t, data["count"])
	})
}

// TestOptionTypeNode demonstrates optional type creation
func TestOptionTypeNode(t *testing.T) {
	t.Run("OptionalString", func(t *testing.T) {
		// Create option<string> with u8 prefix
		itemType := Utf8String()
		optionType := NewOptionTypeNodeWithPrefix(itemType, *U8())

		// Validate
		err := optionType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindOptionType, optionType.Kind())
		assert.Equal(t, itemType, optionType.Item)

		typeInfo := optionType.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)

		// Test JSON serialization
		jsonData, err := optionType.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "optionTypeNode", data["kind"])
		assert.NotNil(t, data["item"])
		assert.NotNil(t, data["prefix"])
	})
}

// TestComplexStructExample demonstrates building a complex struct representing a Solana account
func TestComplexStructExample(t *testing.T) {
	t.Run("TokenAccountStruct", func(t *testing.T) {
		// Build a token account structure similar to SPL Token
		builder := NewStructTypeNodeBuilder()

		tokenAccount := builder.
			AddField("mint", PublicKey()).
			AddField("owner", PublicKey()).
			AddField("amount", U64()).
			AddFieldWithDefault(
				"delegateOption",
				NewOptionTypeNodeWithPrefix(PublicKey(), *U8()),
				NewNoneValueNode(NewOptionTypeNodeWithPrefix(PublicKey(), *U8())),
				DefaultValueStrategyOptional,
			).
			AddField("state", U8()).
			AddFieldWithDocs(
				"isNative",
				NewOptionTypeNodeWithPrefix(U64(), *U8()),
				Docs{Description: "If this account is associated with the native mint, this field will be set to the equivalent amount of SOL"},
			).
			Build()

		// Validate the complex structure
		err := tokenAccount.Validate()
		require.NoError(t, err)

		// Check structure
		assert.Equal(t, NodeKindStructType, tokenAccount.Kind())
		assert.Len(t, tokenAccount.Fields, 6)

		// Check specific fields
		mintField := tokenAccount.GetFieldByName("mint")
		require.NotNil(t, mintField)
		assert.Equal(t, NodeKindPublicKeyType, mintField.Type.Kind())

		delegateField := tokenAccount.GetFieldByName("delegateOption")
		require.NotNil(t, delegateField)
		assert.NotNil(t, delegateField.DefaultValue)

		isNativeField := tokenAccount.GetFieldByName("isNative")
		require.NotNil(t, isNativeField)
		assert.NotNil(t, isNativeField.Docs)
		assert.Contains(t, isNativeField.Docs.Description, "native mint")
	})
}

// TestProgramNodeExample demonstrates building a complete program node
func TestProgramNodeExample(t *testing.T) {
	t.Run("SimpleProgramWithAccount", func(t *testing.T) {
		// Create a simple account data structure
		accountData := NewStructTypeNodeBuilder().
			AddField("authority", PublicKey()).
			AddField("balance", U64()).
			Build()

		// Create an account node
		account := NewConcreteAccountNode(
			"myAccount",
			accountData,
		).WithDocs(Docs{Description: "A simple account for demonstration"})

		// Create a program node
		program := NewConcreteProgramNode(
			"myProgram",
			"11111111111111111111111111111112",
			ProgramVersion("1.0.0"),
		).WithOrigin(OriginAnchor).
			AddAccount(account)

		// Validate the program
		err := program.Validate()
		require.NoError(t, err)

		// Check structure
		assert.Equal(t, NodeKindProgram, program.Kind())
		assert.Equal(t, "myProgram", program.GetName())
		assert.Equal(t, "11111111111111111111111111111112", program.GetPublicKey())
		assert.Len(t, program.Accounts, 1)
		assert.Equal(t, OriginAnchor, *program.GetOrigin())

		// Test JSON serialization
		jsonData, err := program.ToJSON()
		require.NoError(t, err)

		// Verify JSON structure
		var data map[string]interface{}
		err = json.Unmarshal(jsonData, &data)
		require.NoError(t, err)

		assert.Equal(t, "programNode", data["kind"])
		assert.Equal(t, "myProgram", data["name"])
		assert.Equal(t, "11111111111111111111111111111112", data["publicKey"])
	})
}

// TestBuilderPattern demonstrates the fluent builder pattern
func TestBuilderPattern(t *testing.T) {
	t.Run("TypeNodeBuilder", func(t *testing.T) {
		// Build a number type using builder
		builder := NewTypeNodeBuilder()
		numberType, err := builder.NumberType(NumberFormatU64, EndiannessBigEndian).Build()
		require.NoError(t, err)

		// Verify result
		concreteType := numberType.(*NumberTypeNode)
		assert.Equal(t, NumberFormatU64, concreteType.Format)
		assert.Equal(t, EndiannessBigEndian, concreteType.Endian)
	})

	t.Run("ValueNodeBuilder", func(t *testing.T) {
		// Build a value using builder
		numberType := U32()
		builder := NewValueNodeBuilder()
		numberValue, err := builder.NumberValue(12345, numberType).Build()
		require.NoError(t, err)

		// Verify result
		assert.Equal(t, 12345.0, numberValue.GetValue())
		assert.Equal(t, numberType, numberValue.GetValueType())
	})

	t.Run("ArrayTypeNodeBuilder", func(t *testing.T) {
		// Build an array type using builder
		builder := NewArrayTypeNodeBuilder()
		arrayType, err := builder.WithItem(U8()).WithFixedCount(32).Build()
		require.NoError(t, err)

		// Verify result
		assert.Equal(t, NodeKindArrayType, arrayType.Kind())
		assert.Equal(t, U8(), arrayType.Item)
		assert.True(t, arrayType.Count.IsFixedSize())
		assert.Equal(t, 32, *arrayType.Count.GetFixedSize())
	})
}

// NodeCounter is a visitor that counts different node types
type NodeCounter struct {
	counts map[NodeKind]int
}

func (nc *NodeCounter) Visit(node Node) error {
	if nc.counts == nil {
		nc.counts = make(map[NodeKind]int)
	}
	nc.counts[node.Kind()]++
	return nil
}

func (nc *NodeCounter) VisitChildren() bool {
	return true
}

// TestVisitorPattern demonstrates the visitor pattern for node traversal
func TestVisitorPattern(t *testing.T) {

	t.Run("CountNodeTypes", func(t *testing.T) {
		// Create a complex structure
		structType := NewStructTypeNodeBuilder().
			AddField("id", U64()).
			AddField("data", NewArrayTypeNode(U8(), NewFixedCountNode(32))).
			AddField("owner", PublicKey()).
			Build()

		// Walk the structure and count nodes
		counter := &NodeCounter{}
		walker := NewWalker(counter)
		err := walker.Walk(structType)
		require.NoError(t, err)

		// Verify counts
		assert.Equal(t, 1, counter.counts[NodeKindStructType])
		assert.Equal(t, 3, counter.counts[NodeKindStructFieldType])
		assert.Equal(t, 2, counter.counts[NodeKindNumberType]) // u64 + u8
		assert.Equal(t, 1, counter.counts[NodeKindPublicKeyType])
		assert.Equal(t, 1, counter.counts[NodeKindArrayType])
		assert.Equal(t, 1, counter.counts[NodeKindFixedCountNode])
	})
}

// TestNodeRegistration demonstrates the node registry system
func TestNodeRegistration(t *testing.T) {
	t.Run("RegisterAndCreateNodes", func(t *testing.T) {
		registry := NewNodeRegistry()

		// Register factories
		registry.Register(NodeKindNumberType, &NumberTypeNodeFactory{})
		registry.Register(NodeKindStringType, &StringTypeNodeFactory{})
		registry.Register(NodeKindPublicKeyType, &PublicKeyTypeNodeFactory{})

		// Create nodes through registry
		numberType, err := registry.Create(NodeKindNumberType)
		require.NoError(t, err)
		assert.Equal(t, NodeKindNumberType, numberType.Kind())

		stringType, err := registry.Create(NodeKindStringType)
		require.NoError(t, err)
		assert.Equal(t, NodeKindStringType, stringType.Kind())

		pubkeyType, err := registry.Create(NodeKindPublicKeyType)
		require.NoError(t, err)
		assert.Equal(t, NodeKindPublicKeyType, pubkeyType.Kind())
	})
}

// TestTransformationPipeline demonstrates node transformation capabilities
func TestTransformationPipeline(t *testing.T) {
	t.Run("SimpleTransformation", func(t *testing.T) {
		// Create a transformation that changes endianness
		endianTransform := func(node Node) (Node, error) {
			if numberNode, ok := node.(*NumberTypeNode); ok {
				if numberNode.Endian == EndiannessLittleEndian {
					return NewNumberTypeNode(numberNode.Format, EndiannessBigEndian), nil
				}
			}
			return node, nil
		}

		// Create pipeline
		pipeline := NewPipeline[Node]().AddStep(endianTransform)

		// Apply transformation
		original := NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)
		transformed, err := pipeline.Execute(original)
		require.NoError(t, err)

		// Verify transformation
		transformedNumber := transformed.(*NumberTypeNode)
		assert.Equal(t, EndiannessBigEndian, transformedNumber.Endian)
		assert.Equal(t, NumberFormatU32, transformedNumber.Format)
	})
}

// TestValidationExamples demonstrates various validation scenarios
func TestValidationExamples(t *testing.T) {


	t.Run("NumberValueRangeValidation", func(t *testing.T) {
		// Test u8 range validation
		u8Type := NewNumberTypeNode(NumberFormatU8, EndiannessLittleEndian)

		// Valid u8 value
		validValue := NewNumberValueNode(128, u8Type)
		err := validValue.Validate()
		assert.NoError(t, err)

		// Invalid u8 value (too large)
		invalidValue := NewNumberValueNode(256, u8Type)
		err = invalidValue.Validate()
		assert.Error(t, err)

		// Invalid u8 value (negative)
		negativeValue := NewNumberValueNode(-1, u8Type)
		err = negativeValue.Validate()
		assert.Error(t, err)
	})
}

// TestMapTypeNode demonstrates map type node creation and validation
func TestMapTypeNode(t *testing.T) {
	t.Run("MapTypeNodeWithRemainderCount", func(t *testing.T) {
		// Create key and value types
		keyType := NewStringTypeNode(BytesEncodingUtf8)
		valueType := NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)

		// Create a map type node with remainder count
		mapType := NewMapTypeNodeWithRemainderCount(keyType, valueType)

		// Validate the node
		err := mapType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindMapType, mapType.Kind())
		assert.Equal(t, keyType, mapType.Key)
		assert.Equal(t, valueType, mapType.Value)
		assert.NotNil(t, mapType.Count)

		// Map with remainder count should not be sized
		typeInfo := mapType.GetTypeInfo()
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)

		// Test JSON serialization
		jsonData, err := mapType.ToJSON()
		require.NoError(t, err)

		var parsed map[string]interface{}
		err = json.Unmarshal(jsonData, &parsed)
		require.NoError(t, err)

		assert.Equal(t, "mapTypeNode", parsed["kind"])
		assert.NotNil(t, parsed["key"])
		assert.NotNil(t, parsed["value"])
		assert.NotNil(t, parsed["count"])

		// Test cloning
		cloned := mapType.Clone()
		assert.Equal(t, mapType.Kind(), cloned.Kind())
	})

	t.Run("MapTypeNodeWithFixedCount", func(t *testing.T) {
		// Create key and value types
		keyType := NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)
		valueType := NewNumberTypeNode(NumberFormatU64, EndiannessLittleEndian)

		// Create a fixed count node
		fixedCount := NewFixedCountNode(5)

		// Create a map type node with fixed count
		mapType := NewMapTypeNode(keyType, valueType, fixedCount)

		// Validate the node
		err := mapType.Validate()
		require.NoError(t, err)

		// Map with fixed count should be sized since both key and value are sized
		typeInfo := mapType.GetTypeInfo()
		assert.True(t, typeInfo.IsSized)
		assert.NotNil(t, typeInfo.Size)
		expectedSize := (4 + 8) * 5 // (keySize + valueSize) * count
		assert.Equal(t, expectedSize, *typeInfo.Size)

		// Test JSON serialization
		jsonData, err := mapType.ToJSON()
		require.NoError(t, err)

		var parsed map[string]interface{}
		err = json.Unmarshal(jsonData, &parsed)
		require.NoError(t, err)

		assert.Equal(t, "mapTypeNode", parsed["kind"])
		assert.NotNil(t, parsed["key"])
		assert.NotNil(t, parsed["value"])
		assert.NotNil(t, parsed["count"])
	})

	t.Run("MapTypeNodeBuilder", func(t *testing.T) {
		// Create key and value types
		keyType := NewStringTypeNode(BytesEncodingUtf8)
		valueType := NewBooleanTypeNode(1)

		// Create a map type node using the builder
		builder := NewMapTypeNodeBuilder()
		mapType, err := builder.WithKey(keyType).WithValue(valueType).Build()
		require.NoError(t, err)

		// Validate the node
		err = mapType.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindMapType, mapType.Kind())
		assert.Equal(t, keyType, mapType.Key)
		assert.Equal(t, valueType, mapType.Value)
		assert.NotNil(t, mapType.Count)

		// Test with explicit count
		fixedCount := NewFixedCountNode(3)
		mapTypeWithCount, err := builder.WithCount(fixedCount).Build()
		require.NoError(t, err)

		assert.Equal(t, fixedCount, mapTypeWithCount.Count)
	})
}

// TestTupleValueNode demonstrates tuple value node creation and validation
func TestTupleValueNode(t *testing.T) {
	t.Run("TupleValueNode", func(t *testing.T) {
		// Create item values
		numberValue := NewNumberValueNode(42, NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian))
		stringValue := NewStringValueNode("test", NewStringTypeNode(BytesEncodingUtf8))

		// Create a tuple type that matches our values
		tupleType := NewTupleTypeNode(numberValue.GetValueType(), stringValue.GetValueType())

		// Create a tuple value node
		tupleValue := NewTupleValueNode(tupleType, numberValue, stringValue)

		// Validate the node
		err := tupleValue.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindTupleValue, tupleValue.Kind())
		assert.Equal(t, 2, len(tupleValue.Items))
		assert.Equal(t, numberValue, tupleValue.Items[0])
		assert.Equal(t, stringValue, tupleValue.Items[1])

		// Test GetValue
		values := tupleValue.GetValue()
		assert.NotNil(t, values)
		valueSlice, ok := values.([]interface{})
		assert.True(t, ok)
		assert.Equal(t, 2, len(valueSlice))
		assert.Equal(t, float64(42), valueSlice[0])
		assert.Equal(t, "test", valueSlice[1])

		// Test JSON serialization
		jsonData, err := tupleValue.ToJSON()
		require.NoError(t, err)

		var parsed map[string]interface{}
		err = json.Unmarshal(jsonData, &parsed)
		require.NoError(t, err)

		assert.Equal(t, "tupleValueNode", parsed["kind"])
		assert.NotNil(t, parsed["items"])

		// Test cloning
		cloned := tupleValue.Clone()
		assert.Equal(t, tupleValue.Kind(), cloned.Kind())
	})

	t.Run("TupleValueNodeBuilder", func(t *testing.T) {
		// Create item values
		numberValue := NewNumberValueNode(42, NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian))
		stringValue := NewStringValueNode("test", NewStringTypeNode(BytesEncodingUtf8))

		// Create a tuple type that matches our values
		tupleType := NewTupleTypeNode(numberValue.GetValueType(), stringValue.GetValueType())

		// Create a tuple value node using the builder
		builder := NewTupleValueNodeBuilder()
		tupleValue, err := builder.WithType(tupleType).AddItem(numberValue).AddItem(stringValue).Build()
		require.NoError(t, err)

		// Validate the node
		err = tupleValue.Validate()
		require.NoError(t, err)

		// Check properties
		assert.Equal(t, NodeKindTupleValue, tupleValue.Kind())
		assert.Equal(t, 2, len(tupleValue.Items))
	})
}
