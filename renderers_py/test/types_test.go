package test

import (
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// TestDiscriminatedUnions tests discriminated union types rendering
func TestDiscriminatedUnions(t *testing.T) {
	// Create an enum type node with variants (discriminated union)
	quitVariant := node_types.EnumEmpty("quit")
	writeVariant := node_types.NewEnumTupleVariantTypeNode("write", node_types.NewTupleTypeNode(node_types.Utf8String()))
	moveVariant := node_types.NewEnumStructVariantTypeNode("move", node_types.Struct(
		node_types.Field("x", node_types.U32()),
		node_types.Field("y", node_types.U32()),
	))

	eventTypeNode := node_types.DefinedType("event", node_types.Enum(quitVariant, writeVariant, moveVariant))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(eventTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/event.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test discriminated union types export
	t.Run("ExportsDiscriminatedUnionTypes", func(t *testing.T) {
		// Check for EventKind union type
		if err := validator.Contains("types/event.py", "EventKind = typing.Union["); err != nil {
			t.Error(err)
		}

		// Check for Quit, Write, Move classes
		if err := validator.HasClass("types/event.py", "Quit"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/event.py", "Write"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/event.py", "Move"); err != nil {
			t.Error(err)
		}
	})

	// Test discriminated layout
	t.Run("ExportsDiscriminatedLayout", func(t *testing.T) {
		// Check for EnumForCodegen layout
		if err := validator.Contains("types/event.py", "layout = EnumForCodegen("); err != nil {
			t.Error(err)
		}

		// Check for variant layouts
		if err := validator.Contains("types/event.py", "\"Quit\" / borsh.CStruct()"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/event.py", "\"Write\" / borsh.CStruct("); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/event.py", "\"Move\" / borsh.CStruct("); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/event.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestFixedSizeTypes tests fixed size types rendering
func TestFixedSizeTypes(t *testing.T) {
	// Create a defined type with fixed size string
	myTypeNode := node_types.DefinedType("myType", node_types.NewFixedSizeTypeNode(10, node_types.Utf8String()))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test fixed size codec rendering
	t.Run("RendersFixedSizeCodec", func(t *testing.T) {
		// Check for FixedSizeString
		if err := validator.Contains("types/myType.py", "FixedSizeString(10, \"utf8\")"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = str"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestFixedSizeWithStruct tests fixed size types within struct
func TestFixedSizeWithStruct(t *testing.T) {
	// Create a struct with fixed size field
	myTypeNode := node_types.DefinedType("myType", node_types.Struct(
		node_types.Field("contentType", node_types.NewFixedSizeTypeNode(10, node_types.Utf8String())),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/myType.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test fixed size in struct
	t.Run("RendersFixedSizeInStruct", func(t *testing.T) {
		// Check for FixedSizeString in struct field
		if err := validator.Contains("types/myType.py", "\"contentType\" / FixedSizeString(10, \"utf8\")"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestHiddenPrefixTypes tests hidden prefix types rendering
func TestHiddenPrefixTypes(t *testing.T) {
	// Create constant values for prefix
	stringConst := *node_types.NewConstantValueNode(node_types.Utf8String(), node_types.StringVal("hello world"))
	bytesConst := *node_types.ConstBytes([]byte{0xff})

	// Create a struct with hidden prefix field
	myTypeNode := node_types.DefinedType("myType", node_types.Struct(
		node_types.Field("myType", node_types.NewHiddenPrefixTypeNode(node_types.U32(), stringConst, bytesConst)),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/myType.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test hidden prefix codec rendering
	t.Run("RendersHiddenPrefixCodec", func(t *testing.T) {
		// Check for HiddenPrefixAdapter
		if err := validator.Contains("types/myType.py", "HiddenPrefixAdapter"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "HiddenPrefixAdapter"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestSizePrefixTypes tests size prefix types rendering
func TestSizePrefixTypes(t *testing.T) {
	// Create a defined type with size prefix
	myTypeNode := node_types.DefinedType("myType", node_types.SizePrefix(node_types.Utf8String(), node_types.U32()))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test size prefix codec rendering
	t.Run("RendersSizePrefixCodec", func(t *testing.T) {
		// Check for borsh.String (size prefix is handled by borsh)
		if err := validator.Contains("types/myType.py", "borsh.String"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = str"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestHiddenSuffixTypes tests hidden suffix types rendering
func TestHiddenSuffixTypes(t *testing.T) {
	// Create constant values for suffix
	stringConst := *node_types.NewConstantValueNode(node_types.Utf8String(), node_types.StringVal("hello world"))
	bytesConst := *node_types.ConstBytes([]byte{0xff})

	// Create a struct with hidden suffix field
	myTypeNode := node_types.DefinedType("myType", node_types.Struct(
		node_types.Field("myType", node_types.NewHiddenSuffixTypeNode(node_types.U32(), stringConst, bytesConst)),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/myType.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test hidden suffix codec rendering
	t.Run("RendersHiddenSuffixCodec", func(t *testing.T) {
		// Check for HiddenSuffixAdapter
		if err := validator.Contains("types/myType.py", "HiddenSuffixAdapter"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "HiddenSuffixAdapter"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestPostOffsetTypes tests post offset types rendering
func TestPostOffsetTypes(t *testing.T) {
	// Create a defined type with post offset
	myTypeNode := node_types.DefinedType("myType", node_types.NewPostOffsetTypeNode(node_types.U32(), 4))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test post offset codec rendering
	t.Run("RendersPostOffsetCodec", func(t *testing.T) {
		// Check for PostOffset
		if err := validator.Contains("types/myType.py", "PostOffset(borsh.U32, 4)"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = int"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "PostOffset"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestPreOffsetTypes tests pre offset types rendering
func TestPreOffsetTypes(t *testing.T) {
	// Create a defined type with pre offset
	myTypeNode := node_types.DefinedType("myType", node_types.NewPreOffsetTypeNode(node_types.U32(), 4))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test pre offset codec rendering
	t.Run("RendersPreOffsetCodec", func(t *testing.T) {
		// Check for PreOffset
		if err := validator.Contains("types/myType.py", "PreOffset(borsh.U32, 4)"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = int"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "PreOffset"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestRemainderOptionTypes tests remainder option types rendering
func TestRemainderOptionTypes(t *testing.T) {
	// Create a defined type with remainder option
	myTypeNode := node_types.DefinedType("myType", node_types.NewRemainderOptionTypeNode(node_types.PublicKey()))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test remainder option codec rendering
	t.Run("RendersRemainderOptionCodec", func(t *testing.T) {
		// Check for RemainderOption
		if err := validator.Contains("types/myType.py", "RemainderOption(BorshPubkey)"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = SolPubkey"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "RemainderOption"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestSolAmountTypes tests sol amount types rendering
func TestSolAmountTypes(t *testing.T) {
	// Create a defined type with sol amount
	myTypeNode := node_types.DefinedType("myType", node_types.NewSolAmountTypeNode(node_types.U64()))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test sol amount codec rendering
	t.Run("RendersSolAmountCodec", func(t *testing.T) {
		// Check for borsh.U64 (sol amount is just the underlying number)
		if err := validator.Contains("types/myType.py", "borsh.U64"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = int"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestZeroableOptionTypes tests zeroable option types rendering
func TestZeroableOptionTypes(t *testing.T) {
	// Create a defined type with zeroable option
	myTypeNode := node_types.DefinedType("myType", node_types.NewZeroableOptionTypeNode(node_types.PublicKey()))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(myTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/myType.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test zeroable option codec rendering
	t.Run("RendersZeroableOptionCodec", func(t *testing.T) {
		// Check for ZeroableOption
		if err := validator.Contains("types/myType.py", "ZeroableOption(BorshPubkey,None,\"publicKey\")"); err != nil {
			t.Error(err)
		}

		// Check for pyType
		if err := validator.Contains("types/myType.py", "pyType = SolPubkey"); err != nil {
			t.Error(err)
		}

		// Check for import
		if err := validator.ContainsImport("types/myType.py", "..shared", "ZeroableOption"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/myType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestPrefixStringOnDefinedType tests rendering a prefix string on a defined type
func TestPrefixStringOnDefinedType(t *testing.T) {
	// Create a defined type with a struct containing a size prefix string
	blobTypeNode := node_types.DefinedType("blob", node_types.Struct(
		node_types.Field("contentType", node_types.SizePrefix(node_types.Utf8String(), node_types.U8())),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(blobTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/blob.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test prefix string rendering
	t.Run("RendersPrefixStringOnDefinedType", func(t *testing.T) {
		// Check for size prefix string field
		if err := validator.Contains("types/blob.py", "\"contentType\" / borsh.String"); err != nil {
			t.Error(err)
		}

		// Check for contentType field in pyType
		if err := validator.Contains("types/blob.py", "contentType: str"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/blob.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestScalarEnum tests rendering a scalar enum (enum with only empty variants)
func TestScalarEnum(t *testing.T) {
	// Create a defined type with a scalar enum (only empty variants)
	tagTypeNode := node_types.DefinedType("tag", node_types.Enum(
		node_types.EnumEmpty("Uninitialized"),
		node_types.EnumEmpty("Account"),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(tagTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test scalar enum rendering
	t.Run("RendersScalarEnum", func(t *testing.T) {
		// Check for TagKind union type
		if err := validator.Contains("types/tag.py", "TagKind = typing.Union["); err != nil {
			t.Error(err)
		}

		// Check for Uninitialized and Account classes
		if err := validator.HasClass("types/tag.py", "Uninitialized"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/tag.py", "Account"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/tag.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestNonScalarEnum tests rendering a non-scalar enum (enum with struct variants)
func TestRemainingAccountsSlice(t *testing.T) {
	// Create the AccountsType enum as defined in accountsType.py
	accountsTypeEnum := node_types.Enum(
		node_types.EnumEmpty("transferHookA"),
		node_types.EnumEmpty("transferHookB"),
		node_types.EnumEmpty("transferHookReward"),
		node_types.EnumEmpty("transferHookInput"),
		node_types.EnumEmpty("transferHookIntermediate"),
		node_types.EnumEmpty("transferHookOutput"),
		node_types.EnumEmpty("supplementalTickArrays"),
		node_types.EnumEmpty("supplementalTickArraysOne"),
		node_types.EnumEmpty("supplementalTickArraysTwo"),
	)
	accountsTypeNode := node_types.DefinedType("accountsType", accountsTypeEnum)

	// Create the RemainingAccountsSlice struct with proper nested type
	remainingAccountsSliceStruct := node_types.Struct(
		node_types.Field("accountsType", node_types.NewDefinedTypeLinkNode("accountsType")),
		node_types.Field("length", node_types.U8()),
	)
	remainingAccountsSliceTypeNode := node_types.DefinedType("remainingAccountsSlice", remainingAccountsSliceStruct)

	// Create a program node with both defined types
	programNode := node_types.NewConcreteProgramNode("testProgram", "11111111111111111111111111111112", "0.1.0")
	programNode = programNode.AddDefinedType(accountsTypeNode)
	programNode = programNode.AddDefinedType(remainingAccountsSliceTypeNode)

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor with program context
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())
	// Set program context by visiting program first
	_ = visitor.VisitProgram(programNode)
	// The visitor should now have the program context set

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(remainingAccountsSliceTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/remainingAccountsSlice.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test RemainingAccountsSlice rendering
	t.Run("RendersRemainingAccountsSlice", func(t *testing.T) {
		// Check for RemainingAccountsSliceJSON TypedDict
		if err := validator.Contains("types/remainingAccountsSlice.py", "class RemainingAccountsSliceJSON(typing.TypedDict):"); err != nil {
			t.Error(err)
		}

		// Check for accountsType field in JSON
		if err := validator.Contains("types/remainingAccountsSlice.py", "accountsType: accountsType.AccountsTypeJSON"); err != nil {
			t.Error(err)
		}

		// Check for length field in JSON
		if err := validator.Contains("types/remainingAccountsSlice.py", "length: int"); err != nil {
			t.Error(err)
		}

		// Check for RemainingAccountsSlice class
		if err := validator.HasClass("types/remainingAccountsSlice.py", "RemainingAccountsSlice"); err != nil {
			t.Error(err)
		}

		// Check for nested layout usage
		if err := validator.Contains("types/remainingAccountsSlice.py", "\"accountsType\" / accountsType.layout"); err != nil {
			t.Error(err)
		}

		// Check for length field in layout
		if err := validator.Contains("types/remainingAccountsSlice.py", "\"length\" / borsh.U8"); err != nil {
			t.Error(err)
		}

		// Check for from_decoded method calling nested type
		if err := validator.Contains("types/remainingAccountsSlice.py", "accountsType=accountsType.from_decoded(obj[\"accountsType\"])"); err != nil {
			t.Error(err)
		}

		// Check for to_encodable method calling nested type
		if err := validator.Contains("types/remainingAccountsSlice.py", "accountsType\": self.accountsType.to_encodable()"); err != nil {
			t.Error(err)
		}

		// Check for to_json method calling nested type
		if err := validator.Contains("types/remainingAccountsSlice.py", "accountsType\": self.accountsType.to_json()"); err != nil {
			t.Error(err)
		}

		// Check for from_json method calling nested type
		if err := validator.Contains("types/remainingAccountsSlice.py", "accountsType=accountsType.from_json(obj[\"accountsType\"])"); err != nil {
			t.Error(err)
		}

		// Check for from_decoded method
		if err := validator.HasMethod("types/remainingAccountsSlice.py", "from_decoded"); err != nil {
			t.Error(err)
		}

		// Check for to_encodable method
		if err := validator.HasMethod("types/remainingAccountsSlice.py", "to_encodable"); err != nil {
			t.Error(err)
		}

		// Check for to_json method
		if err := validator.HasMethod("types/remainingAccountsSlice.py", "to_json"); err != nil {
			t.Error(err)
		}

		// Check for from_json method
		if err := validator.HasMethod("types/remainingAccountsSlice.py", "from_json"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/remainingAccountsSlice.py"); err != nil {
			t.Error(err)
		}
	})
}

func TestNonScalarEnum(t *testing.T) {
	// Create a defined type with a non-scalar enum (mixed empty and struct variants)
	tagWithStructTypeNode := node_types.DefinedType("tagWithStruct", node_types.Enum(
		node_types.EnumEmpty("Uninitialized"),
		node_types.NewEnumStructVariantTypeNode("Account", node_types.Struct(
			node_types.Field("contentType", node_types.SizePrefix(node_types.Utf8String(), node_types.U8())),
		)),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the defined type node
	renderMap := visitor.VisitDefinedType(tagWithStructTypeNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("types/tagWithStruct.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test non-scalar enum rendering
	t.Run("RendersNonScalarEnum", func(t *testing.T) {
		// Check for AccountValue TypedDict
		if err := validator.Contains("types/tagWithStruct.py", "class AccountValue(typing.TypedDict):"); err != nil {
			t.Error(err)
		}

		// Check for contentType in AccountValue
		if err := validator.Contains("types/tagWithStruct.py", "contentType: str"); err != nil {
			t.Error(err)
		}

		// Check for Account class with value field
		if err := validator.HasClass("types/tagWithStruct.py", "Account"); err != nil {
			t.Error(err)
		}

		// Check for toJSON method content
		if err := validator.Contains("types/tagWithStruct.py", "kind=\"Account\""); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/tagWithStruct.py", "value = {"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/tagWithStruct.py", "\"contentType\": self.contentType"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("types/tagWithStruct.py"); err != nil {
			t.Error(err)
		}
	})
}
