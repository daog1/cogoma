package node_types

import (
	"fmt"
	"reflect"

	"github.com/bytedance/sonic/ast"
)

// FromJSONTypeNode creates a TypeNode from a JSON AST node
// This implementation uses the FromJSONTypeNodeObj generic function
/*
func FromJSONTypeNode(jsonNode *ast.Node) (TypeNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node TypeNode
	switch kind {
	case "numberTypeNode":
		// Create a new NumberTypeNode
		numberNode := &NumberTypeNode{}
		numberNode.kind = NodeKindNumberType
		node = FromJSONTypeNodeObj(numberNode, jsonNode)

		// Set type info
		size := node.(*NumberTypeNode).Format.GetBitSize() / 8
		node.(*NumberTypeNode).typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}

	case "stringTypeNode":
		// Create a new StringTypeNode
		stringNode := &StringTypeNode{}
		stringNode.kind = NodeKindStringType
		node = FromJSONTypeNodeObj(stringNode, jsonNode)

		// Set type info
		node.(*StringTypeNode).typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    false,
			Size:       nil,
		}

	case "booleanTypeNode":
		// Create a new BooleanTypeNode
		booleanNode := &BooleanTypeNode{}
		booleanNode.kind = NodeKindBooleanType
		node = FromJSONTypeNodeObj(booleanNode, jsonNode)

		// Set type info
		size := node.(*BooleanTypeNode).Size
		node.(*BooleanTypeNode).typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}

	case "bytesTypeNode":
		// Create a new BytesTypeNode
		bytesNode := &BytesTypeNode{}
		bytesNode.kind = NodeKindBytesType
		node = FromJSONTypeNodeObj(bytesNode, jsonNode)

		// Set type info
		node.(*BytesTypeNode).typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    false,
			Size:       nil,
		}

	case "publicKeyTypeNode":
		// Create a new PublicKeyTypeNode
		publicKeyNode := &PublicKeyTypeNode{}
		publicKeyNode.kind = NodeKindPublicKeyType
		node = FromJSONTypeNodeObj(publicKeyNode, jsonNode)

		// Set type info
		size := 32 // Solana public keys are 32 bytes
		node.(*PublicKeyTypeNode).typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}

	case "structTypeNode":
		// Create a new StructTypeNode
		structNode := &StructTypeNode{}
		structNode.kind = NodeKindStructType
		// Use reflection to populate fields
		populateAnyNodeFields(structNode, jsonNode)
		node = structNode

	default:
		return nil, fmt.Errorf("unsupported type node kind: %s", kind)
	}

	return node, nil
}*/
/*
// FromJSONLinkNode creates a LinkNode from a JSON AST node
func FromJSONLinkNode(jsonNode *ast.Node) (LinkNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node LinkNode
	switch kind {
	case "pdaLinkNode":
		// Create a new PdaLinkNode
		linkNode := &PdaLinkNode{}
		linkNode.kind = NodeKindPdaLink
		populateAnyNodeFields(linkNode, jsonNode)
		node = linkNode

	case "accountLinkNode":
		// Create a new AccountLinkNode
		linkNode := &AccountLinkNode{}
		linkNode.kind = NodeKindAccountLink
		populateAnyNodeFields(linkNode, jsonNode)
		node = linkNode

	case "definedTypeLinkNode":
		// Create a new DefinedTypeLinkNode
		linkNode := &DefinedTypeLinkNode{}
		linkNode.kind = NodeKindDefinedTypeLink
		populateAnyNodeFields(linkNode, jsonNode)
		node = linkNode

	default:
		return nil, fmt.Errorf("unsupported link node kind: %s", kind)
	}

	return node, nil
}

// FromJSONErrorNode creates an ErrorNode from a JSON AST node
func FromJSONErrorNode(jsonNode *ast.Node) (ErrorNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node ErrorNode
	switch kind {
	case "errorNode":
		// Create a new ConcreteErrorNode
		errorNode := &ConcreteErrorNode{}
		errorNode.kind = NodeKindError
		populateAnyNodeFields(errorNode, jsonNode)
		node = errorNode

	default:
		return nil, fmt.Errorf("unsupported error node kind: %s", kind)
	}

	return node, nil
}
func FromJSONInstructionNode(jsonNode *ast.Node) (InstructionNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node InstructionNode
	switch kind {
	case "instructionNode":
		// Create a new ConcreteInstructionNode
		instructionNode := &ConcreteInstructionNode{}
		instructionNode.kind = NodeKindInstruction
		populateAnyNodeFields(instructionNode, jsonNode)
		node = instructionNode

	default:
		return nil, fmt.Errorf("unsupported instruction node kind: %s", kind)
	}

	return node, nil
}

// FromJSONDefinedTypeNode creates a DefinedTypeNode from a JSON AST node
func FromJSONDefinedTypeNode(jsonNode *ast.Node) (DefinedTypeNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node DefinedTypeNode
	switch kind {
	case "definedTypeNode":
		// Create a new ConcreteDefinedTypeNode
		definedTypeNode := &ConcreteDefinedTypeNode{}
		definedTypeNode.kind = NodeKindDefinedType
		populateAnyNodeFields(definedTypeNode, jsonNode)
		node = definedTypeNode

	default:
		return nil, fmt.Errorf("unsupported defined type node kind: %s", kind)
	}

	return node, nil
}

// FromJSONDiscriminatorNode creates a DiscriminatorNode from a JSON AST node
func FromJSONDiscriminatorNode(jsonNode *ast.Node) (DiscriminatorNode, error) {
	// Get the kind from the JSON node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Create the appropriate node based on the kind
	var node DiscriminatorNode
	switch kind {
	case "constantDiscriminatorNode":
		// Create a new ConstantDiscriminatorNode
		discNode := &ConstantDiscriminatorNode{}
		discNode.kind = NodeKindConstantDiscriminator
		// Use reflection to populate fields
		populateAnyNodeFields(discNode, jsonNode)
		node = discNode

	case "fieldDiscriminatorNode":
		// Create a new FieldDiscriminatorNode
		discNode := &FieldDiscriminatorNode{}
		discNode.kind = NodeKindFieldDiscriminator
		// Use reflection to populate fields
		populateAnyNodeFields(discNode, jsonNode)
		node = discNode

	case "sizeDiscriminatorNode":
		// Create a new SizeDiscriminatorNode
		discNode := &SizeDiscriminatorNode{}
		discNode.kind = NodeKindSizeDiscriminator
		// Use reflection to populate fields
		populateAnyNodeFields(discNode, jsonNode)
		node = discNode

	default:
		return nil, fmt.Errorf("unsupported discriminator node kind: %s", kind)
	}

	return node, nil
}
*/
// nodeTypeRegistry maps JSON node kinds to their creation functions
var nodeTypeRegistry = map[string]func() Node{
	"programNode": func() Node {
		return &ConcreteProgramNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindProgram}}}
	},
	"accountNode": func() Node {
		return &ConcreteAccountNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindAccount}}}
	},
	"instructionNode": func() Node {
		return &ConcreteInstructionNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstruction}}}
	},
	"instructionAccountNode": func() Node {
		return &ConcreteInstructionAccountNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstructionAccount}}}
	},
	"instructionArgumentNode": func() Node {
		return &ConcreteInstructionArgumentNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstructionArgument}}}
	},
	"definedTypeNode": func() Node {
		return &ConcreteDefinedTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindDefinedType}}}
	},
	"errorNode": func() Node {
		return &ConcreteErrorNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindError}}}
	},
	"structTypeNode": func() Node {
		return &StructTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindStructType}}}}
	},
	"structFieldTypeNode": func() Node {
		return &StructFieldTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindStructFieldType}}}}
	},
	"numberTypeNode": func() Node {
		node := &NumberTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindNumberType}}}}
		// Set default type info
		size := NumberFormatU64.GetBitSize() / 8
		node.typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}
		return node
	},
	"stringTypeNode": func() Node {
		node := &StringTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindStringType}}}}
		// Set default type info
		node.typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    false,
			Size:       nil,
		}
		return node
	},
	"booleanTypeNode": func() Node {
		node := &BooleanTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindBooleanType}}}}
		// Set default type info
		size := node.Size
		node.typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}
		return node
	},
	"bytesTypeNode": func() Node {
		node := &BytesTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindBytesType}}}}
		// Set default type info
		node.typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    false,
			Size:       nil,
		}
		return node
	},
	"publicKeyTypeNode": func() Node {
		node := &PublicKeyTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindPublicKeyType}}}}
		// Set default type info
		size := 32 // Solana public keys are 32 bytes
		node.typeInfo = TypeInfo{
			IsNullable: false,
			IsSized:    true,
			Size:       &size,
		}
		return node
	},
	"definedTypeLinkNode": func() Node {
		return &DefinedTypeLinkNode{BaseLinkNode: BaseLinkNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindDefinedTypeLink}}}}
	},
	"accountLinkNode": func() Node {
		return &AccountLinkNode{BaseLinkNode: BaseLinkNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindAccountLink}}}}
	},
	"payerValueNode": func() Node {
		// Create a dummy type for the payer value
		publicKeyType := NewPublicKeyTypeNode()
		return &PayerValueNode{
			BaseValueNode: BaseValueNode{
				BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindPayerValue}},
				valueType:    publicKeyType,
			},
		}
	},
	"numberValueNode": func() Node {
		// Create a dummy type for the number value
		numberType := NewNumberTypeNode(NumberFormatU64, EndiannessLittleEndian)
		return &NumberValueNode{
			BaseValueNode: BaseValueNode{
				BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindNumberValue}},
				valueType:    numberType,
			},
			Number: 0,
		}
	},
	"solAmountTypeNode": func() Node {
		return &SolAmountTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindSolAmountType}}}}
	},
	"enumTypeNode": func() Node {
		return &EnumTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindEnumType}}}}
	},
	"enumEmptyVariantTypeNode": func() Node {
		return &EnumEmptyVariantTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindEnumEmptyVariantType}}}
	},
	"instructionByteDeltaNode": func() Node {
		return &ConcreteInstructionByteDeltaNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstructionByteDelta}}}
	},
	"argumentValueNode": func() Node {
		return &ArgumentValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindArgumentValue}}}}
	},
	"fieldDiscriminatorNode": func() Node {
		return &FieldDiscriminatorNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindFieldDiscriminator}}}
	},
	"sizePrefixTypeNode": func() Node {
		return &SizePrefixTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindSizePrefixType}}}}
	},
	"publicKeyValueNode": func() Node {
		return &PublicKeyValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindPublicKeyValue}}}}
	},
	"sizeDiscriminatorNode": func() Node {
		return &SizeDiscriminatorNode{BaseDiscriminatorNode: BaseDiscriminatorNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindSizeDiscriminator}}}}
	},
	"optionTypeNode": func() Node {
		return &OptionTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindOptionType}}}}
	},
	"noneValueNode": func() Node {
		return &NoneValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindNoneValue}}}}
	},
	"instructionRemainingAccountsNode": func() Node {
		return &ConcreteInstructionRemainingAccountsNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstructionRemainingAccounts}}}
	},
	"identityValueNode": func() Node {
		return &IdentityValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindIdentityValue},
		},
		}}
	},
	"zeroableOptionTypeNode": func() Node {
		return &ZeroableOptionTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindZeroableOptionType}}}}
	},
	"arrayTypeNode": func() Node {
		return &ArrayTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindArrayType}}}}
	},
	"bytesValueNode": func() Node {
		return &BytesValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindBytesValue}}}}
	},
	"booleanValueNode": func() Node {
		return &BooleanValueNode{BaseValueNode: BaseValueNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindBooleanValue}}}}
	},
	"fixedSizeTypeNode": func() Node {
		return &FixedSizeTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindFixedSizeType}}}}
	},
	"pdaValueNode": func() Node {
		return &PdaValueNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindPdaValue}}}
	},
	"pdaLinkNode": func() Node {
		return &PdaLinkNode{BaseLinkNode: BaseLinkNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindPdaLink}}}}
	},
	"accountValueNode": func() Node {
		return &AccountValueNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindAccountValue}}}
	},
	"pdaNode": func() Node {
		return &ConcretePdaNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindPda}}}
	},
	"variablePdaSeedNode": func() Node {
		return &VariablePdaSeedNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindVariablePdaSeedNode}}}
	},
	"pdaSeedValueNode": func() Node {
		return &PdaSeedValueNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindPdaSeedValue}}}
	},
	"remainderOptionTypeNode": func() Node {
		return &RemainderOptionTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindRemainderOptionType}}}}
	},
	"hiddenPrefixTypeNode": func() Node {
		return &HiddenPrefixTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindHiddenPrefixType}}}}
	},
	"remainderCountNode": func() Node {
		return &RemainderCountNode{BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindRemainderCountNode}}}
	},
	"fixedCountNode": func() Node {
		return &FixedCountNode{BaseNode: BaseNode{kind: NodeKindFixedCountNode}}
	},
	"amountTypeNode": func() Node {
		return &AmountTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindAmountType}}}}
	},
	"enumStructVariantTypeNode": func() Node {
		return &EnumStructVariantTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindEnumStructVariantType}}}
	},
	"enumTupleVariantTypeNode": func() Node {
		return &EnumTupleVariantTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindEnumTupleVariantType}}}
	},
	"tupleTypeNode": func() Node {
		return &TupleTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindTupleType}}}}
	},
	"constantValueNode": func() Node {
		return &ConstantValueNode{
			BaseValueNode: BaseValueNode{
				BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindConstantValue}},
				valueType:    nil,
			}}
	},
	"preOffsetTypeNode": func() Node {
		return &PreOffsetTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindPreOffsetType}}}}
	},
	"mapTypeNode": func() Node {
		return &MapTypeNode{BaseTypeNode: BaseTypeNode{BaseJSONNode: BaseJSONNode{BaseNode{kind: NodeKindMapType}}}}
	},
	"prefixedCountNode": func() Node {
		return &PrefixedCountNode{BaseNode: BaseNode{kind: NodeKindPrefixedCountNode}}
	},
	// Add more types as needed
}

// FromJSONNodeInterface creates a Node from a JSON AST node based on its kind
// This function uses a registry-based approach for cleaner type handling
func FromJSONNodeInterface(field reflect.Value, jsonNode *ast.Node) (Node, error) {
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}

	// Look up the creation function in the registry
	createFunc, exists := nodeTypeRegistry[kind]
	if !exists {
		// If not found in registry, try to handle it as a generic node
		// This allows us to handle new node types without crashing
		panic(fmt.Errorf("unknown kind '%s'", kind))
		return nil, fmt.Errorf("unsupported node kind: %s", kind)
	}

	// Create the node using the registered creation function
	node := createFunc()
	//fmt.Printf("new %s \n", kind)

	// Use reflection to populate fields
	populateAnyNodeFields(node, jsonNode)
	//}

	return node, nil
}
func FromJSONRoot(jsonNode *ast.Node) (*RootNode, error) {
	//var node Node
	kindNode := jsonNode.Get("kind")
	if !kindNode.Valid() {
		return nil, fmt.Errorf("missing 'kind' field in JSON node")
	}

	kind, err := kindNode.String()
	if err != nil {
		return nil, fmt.Errorf("failed to get 'kind' field: %w", err)
	}
	switch kind {
	case "rootNode":
		// Create a new RootNode
		rootNode := &RootNode{}
		rootNode.kind = NodeKindRoot
		populateAnyNodeFields(rootNode, jsonNode)
		//node = rootNode
		return rootNode, nil
	}
	return nil, fmt.Errorf("unsupported root node kind: %s", kind)
}

// populateAnyNodeFields uses reflection to populate a Node's fields from a JSON AST node
func populateAnyNodeFields(node Node, jsonNode *ast.Node) {
	nodeValue := reflect.ValueOf(node)
	if nodeValue.Kind() == reflect.Ptr {
		nodeValue = nodeValue.Elem()
	}

	// Make sure it's a struct
	if nodeValue.Kind() != reflect.Struct {
		return
	}

	// Get the reflect.Type of the node
	nodeType := nodeValue.Type()

	// Process all fields, including those from embedded structs
	for i := 0; i < nodeValue.NumField(); i++ {
		field := nodeValue.Field(i)
		fieldType := nodeType.Field(i)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		// Handle anonymous struct fields by processing their fields directly
		// rather than recursing, to ensure we're working with the same jsonNode
		if fieldType.Anonymous && field.Kind() == reflect.Struct {
			// For embedded structs, we process their fields in the same context
			// as the parent struct, using the same jsonNode
			populateStructFields(field, jsonNode)
			continue
		}

		// Get the JSON tag to know the field name in JSON
		jsonTag := fieldType.Tag.Get("json")
		if jsonTag == "" {
			// If no JSON tag, skip this field
			continue
		}

		// Remove options like ",omitempty"
		if idx := stringIndex(jsonTag, ","); idx != -1 {
			jsonTag = jsonTag[:idx]
		}

		// Skip if JSON tag is "-"
		if jsonTag == "-" {
			continue
		}

		// Get the corresponding value from JSON
		jsonValue := jsonNode.Get(jsonTag)
		if !jsonValue.Valid() {
			// Field not present in JSON, skip
			continue
		}

		// Set the field value based on its type
		setAnyNodeFieldValue(field, jsonValue)
	}
}

// populateStructFields populates a generic struct's fields from a JSON AST node
func populateStructFields(structValue reflect.Value, jsonNode *ast.Node) {
	if structValue.Kind() == reflect.Ptr {
		structValue = structValue.Elem()
	}

	// Make sure it's a struct
	if structValue.Kind() != reflect.Struct {
		return
	}

	// Get the reflect.Type of the struct
	structType := structValue.Type()

	// Iterate through all fields of the struct
	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		fieldType := structType.Field(i)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		// Handle anonymous struct fields by recursing into them
		if fieldType.Anonymous && field.Kind() == reflect.Struct {
			populateStructFields(field, jsonNode)
			continue
		}

		// Get the JSON tag to know the field name in JSON
		jsonTag := fieldType.Tag.Get("json")
		if jsonTag == "" {
			// If no JSON tag, skip this field
			continue
		}

		// Remove options like ",omitempty"
		if idx := stringIndex(jsonTag, ","); idx != -1 {
			jsonTag = jsonTag[:idx]
		}

		// Skip if JSON tag is "-"
		if jsonTag == "-" {
			continue
		}

		// Get the corresponding value from JSON
		jsonValue := jsonNode.Get(jsonTag)
		if !jsonValue.Valid() {
			// Field not present in JSON, skip
			continue
		}

		// Debug: Print field info
		//fmt.Printf("Processing struct field %s of type %s with kind %s\n", fieldType.Name, field.Type().String(), field.Kind().String())

		// Set the field value based on its type
		setAnyNodeFieldValue(field, jsonValue)
	}
}

// setAnyNodeFieldValue sets a struct field value from a JSON value
func setAnyNodeFieldValue(field reflect.Value, jsonValue *ast.Node) {
	switch field.Kind() {
	case reflect.String:
		if str, err := jsonValue.String(); err == nil {
			field.SetString(str)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if num, err := jsonValue.Int64(); err == nil {
			field.SetInt(num)
		} else if jsonValue.Type() == ast.V_OBJECT {
			// Handle cases where an int is represented as a numberTypeNode object.
			kindNode := jsonValue.Get("kind")
			if kind, err := kindNode.String(); err == nil && kind == "numberTypeNode" {
				formatNode := jsonValue.Get("format")
				if format, err := formatNode.String(); err == nil {
					bitSize := NumberFormat(format).GetBitSize()
					if bitSize > 0 {
						field.SetInt(int64(bitSize / 8))
					}
				}
			}
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if num, err := jsonValue.Int64(); err == nil {
			field.SetUint(uint64(num))
		}
	case reflect.Float32, reflect.Float64:
		if num, err := jsonValue.Float64(); err == nil {
			field.SetFloat(num)
		}
	case reflect.Bool:
		if b, err := jsonValue.Bool(); err == nil {
			field.SetBool(b)
		}
	case reflect.Ptr:
		if !jsonValue.Exists() {
			// If the JSON value is null, leave the pointer as nil.
			return
		}
		// For pointer fields, we need to create a new instance and set it
		if field.IsNil() {
			elemType := field.Type().Elem()
			switch elemType.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				if num, err := jsonValue.Int64(); err == nil {
					newValue := reflect.New(elemType)
					newValue.Elem().SetInt(num)
					field.Set(newValue)
				}
			case reflect.String:
				if str, err := jsonValue.String(); err == nil {
					newValue := reflect.New(elemType)
					newValue.Elem().SetString(str)
					field.Set(newValue)
				}
			default:
				if newNode, err := FromJSONNodeInterface(field, jsonValue); err == nil && newNode != nil {
					val := reflect.ValueOf(newNode)
					if val.IsValid() && val.Type().AssignableTo(field.Type()) {
						field.Set(val)
					} else {
						panic("invalid node type")
					}
				}
				// Check if the element type implements the Node interface
				/*
					if reflect.TypeOf((*Node)(nil)).Elem().AssignableTo(elemType) {
						// If it's a Node, create a new instance and populate it as a Node
						newValue := reflect.New(elemType)
						populateAnyNodeFields(newValue.Interface().(Node), jsonValue)
						field.Set(newValue)
					} else if elemType.Kind() == reflect.Struct {
						// If it's a pointer to a struct (but not a Node), create a new instance and populate its fields

						newValue := reflect.New(elemType)
						populateStructFields(newValue.Elem(), jsonValue) // Pass the concrete struct value
						field.Set(newValue)
					} else {
						// For other pointer types, we might need specific handling or skip
						// For now, we'll skip them or rely on default Go zero values
					}*/
			}
		}
		return
	case reflect.Slice:
		// For slice fields, we need to handle array values
		handleSliceField(field, jsonValue)
		return

		// For simplicity in this example, we skip other slice fields
		return
	case reflect.Interface:
		if node, err := FromJSONNodeInterface(field, jsonValue); err == nil {
			if node != nil && reflect.TypeOf(node).AssignableTo(field.Type()) {
				field.Set(reflect.ValueOf(node))
			}
		} else {
			// Debug: Print error
			// fmt.Printf("Error creating node: %v\n", err)
		}
		return

	case reflect.Struct:
		// For struct fields, populate its fields directly
		populateAnyNodeFields(field.Addr().Interface().(Node), jsonValue)
		return
	default:
		// For other types, do nothing
		return
	}
}

// stringIndex returns the index of a substring in a string, or -1 if not found
func stringIndex(s, substr string) int {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
