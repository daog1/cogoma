package node_types

// NumberFormat represents different numeric formats supported by Codama
type NumberFormat string

const (
	// Floating point formats
	NumberFormatF32 NumberFormat = "f32"
	NumberFormatF64 NumberFormat = "f64"

	// Signed integer formats
	NumberFormatI8   NumberFormat = "i8"
	NumberFormatI16  NumberFormat = "i16"
	NumberFormatI32  NumberFormat = "i32"
	NumberFormatI64  NumberFormat = "i64"
	NumberFormatI128 NumberFormat = "i128"

	// Unsigned integer formats
	NumberFormatU8   NumberFormat = "u8"
	NumberFormatU16  NumberFormat = "u16"
	NumberFormatU32  NumberFormat = "u32"
	NumberFormatU64  NumberFormat = "u64"
	NumberFormatU128 NumberFormat = "u128"

	// Special formats
	NumberFormatShortU16 NumberFormat = "shortU16" // Variable-length u16 encoding
)

// GetBitSize returns the bit size for a given number format
func (nf NumberFormat) GetBitSize() int {
	switch nf {
	case NumberFormatF32:
		return 32
	case NumberFormatF64:
		return 64
	case NumberFormatI8, NumberFormatU8:
		return 8
	case NumberFormatI16, NumberFormatU16:
		return 16
	case NumberFormatI32, NumberFormatU32:
		return 32
	case NumberFormatI64, NumberFormatU64:
		return 64
	case NumberFormatI128, NumberFormatU128:
		return 128
	case NumberFormatShortU16:
		return 16
	default:
		return 0
	}
}

// Endianness represents byte order for multi-byte numbers
type Endianness string

const (
	EndiannessLittleEndian Endianness = "le"
	EndiannessBigEndian    Endianness = "be"
)

// BytesEncoding represents different encoding formats for byte data
type BytesEncoding string

const (
	// Base64 encoding
	BytesEncodingBase64 BytesEncoding = "base64"

	// Base64URL encoding (URL-safe base64)
	BytesEncodingBase64URL BytesEncoding = "base64url"

	// Hexadecimal encoding
	BytesEncodingHex BytesEncoding = "hex"

	// UTF-8 encoding (for string representation)
	BytesEncodingUtf8 BytesEncoding = "utf8"

	// Base58 encoding
	BytesEncodingBase58 BytesEncoding = "base58"

	// Base16 encoding
	BytesEncodingBase16 BytesEncoding = "base16"

	// Raw bytes (no encoding)
	BytesEncodingRaw BytesEncoding = "raw"
)

// Docs represents documentation for nodes
type Docs struct {
	Description        string   `json:"description,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	Examples           []string `json:"examples,omitempty"`
	Deprecated         bool     `json:"deprecated,omitempty"`
	DeprecationMessage string   `json:"deprecationMessage,omitempty"`
	Since              string   `json:"since,omitempty"`
}

// String returns a string representation of the Docs
func (d Docs) String() string {
	if d.Description != "" {
		return d.Description
	}
	return "No documentation available"
}

// ParseDocs creates a Docs struct from a string or []string
func ParseDocs(docs interface{}) Docs {
	// Return empty Docs if docs is nil
	if docs == nil {
		return Docs{}
	}

	// Handle string
	if str, ok := docs.(string); ok {
		return Docs{
			Description: str,
		}
	}

	// Handle []string
	if strSlice, ok := docs.([]string); ok {
		if len(strSlice) > 0 {
			return Docs{
				Description: strSlice[0],
			}
		}
		return Docs{}
	}

	// Default case
	return Docs{}
}

// Origin represents the origin of a node
type Origin string

const (
	OriginAnchor Origin = "anchor"
	OriginShank  Origin = "shank"
	OriginKinobi Origin = "kinobi"
)

// ProgramVersion represents a semantic version for a program
type ProgramVersion string

// CodamaVersion represents the version of the Codama specification
type CodamaVersion string

const (
	CodamaVersionV1   CodamaVersion = "1.0.0"
	CodamaVersionV0_1 CodamaVersion = "0.1.0"
	CodamaVersionV0_0 CodamaVersion = "0.0.0"
)

// DefaultValueStrategy represents strategies for handling default values
type DefaultValueStrategy string

const (
	DefaultValueStrategyOptional DefaultValueStrategy = "optional"
	DefaultValueStrategyOmitted  DefaultValueStrategy = "omitted"
)

// OptionalAccountStrategy represents strategies for handling optional accounts
type OptionalAccountStrategy string

const (
	OptionalAccountStrategyProgramId OptionalAccountStrategy = "programId"
)

// Node kinds
const (
	NodeKindRoot                         NodeKind = "rootNode"
	NodeKindProgram                      NodeKind = "programNode"
	NodeKindAccount                      NodeKind = "accountNode"
	NodeKindInstruction                  NodeKind = "instructionNode"
	NodeKindDefinedType                  NodeKind = "definedTypeNode"
	NodeKindError                        NodeKind = "errorNode"
	NodeKindPda                          NodeKind = "pdaNode"
	NodeKindVariablePdaSeedNode          NodeKind = "variablePdaSeedNode"
	NodeKindInstructionAccount           NodeKind = "instructionAccountNode"
	NodeKindInstructionArgument          NodeKind = "instructionArgumentNode"
	NodeKindInstructionRemainingAccounts NodeKind = "instructionRemainingAccountsNode"
	NodeKindInstructionByteDelta         NodeKind = "instructionByteDeltaNode"

	// Type node kinds
	NodeKindNumberType      NodeKind = "numberTypeNode"
	NodeKindStringType      NodeKind = "stringTypeNode"
	NodeKindBooleanType     NodeKind = "booleanTypeNode"
	NodeKindBytesType       NodeKind = "bytesTypeNode"
	NodeKindPublicKeyType   NodeKind = "publicKeyTypeNode"
	NodeKindStructType      NodeKind = "structTypeNode"
	NodeKindStructFieldType NodeKind = "structFieldTypeNode"
	NodeKindArrayType       NodeKind = "arrayTypeNode"
	NodeKindOptionType      NodeKind = "optionTypeNode"
	NodeKindEnumType        NodeKind = "enumTypeNode"
	NodeKindTupleType       NodeKind = "tupleTypeNode"
	NodeKindMapType         NodeKind = "mapTypeNode"
	NodeKindSetType         NodeKind = "setTypeNode"
	NodeKindSizePrefixType  NodeKind = "sizePrefixTypeNode"

	// Enum variant type node kinds
	NodeKindEnumEmptyVariantType  NodeKind = "enumEmptyVariantTypeNode"
	NodeKindEnumStructVariantType NodeKind = "enumStructVariantTypeNode"
	NodeKindEnumTupleVariantType  NodeKind = "enumTupleVariantTypeNode"

	// Nested type node kinds
	NodeKindFixedSizeType    NodeKind = "fixedSizeTypeNode"
	NodeKindHiddenPrefixType NodeKind = "hiddenPrefixTypeNode"
	NodeKindHiddenSuffixType NodeKind = "hiddenSuffixTypeNode"
	NodeKindPostOffsetType   NodeKind = "postOffsetTypeNode"
	NodeKindPreOffsetType    NodeKind = "preOffsetTypeNode"
	NodeKindSentinelType     NodeKind = "sentinelTypeNode"

	// Value node kinds
	NodeKindNumberValue      NodeKind = "numberValueNode"
	NodeKindStringValue      NodeKind = "stringValueNode"
	NodeKindBooleanValue     NodeKind = "booleanValueNode"
	NodeKindBytesValue       NodeKind = "bytesValueNode"
	NodeKindPublicKeyValue   NodeKind = "publicKeyValueNode"
	NodeKindStructValue      NodeKind = "structValueNode"
	NodeKindStructFieldValue NodeKind = "structFieldValueNode"
	NodeKindArrayValue       NodeKind = "arrayValueNode"
	NodeKindSomeValue        NodeKind = "someValueNode"
	NodeKindNoneValue        NodeKind = "noneValueNode"
	NodeKindConstantValue    NodeKind = "constantValueNode"

	// Count node kinds
	NodeKindFixedCountNode     NodeKind = "fixedCountNode"
	NodeKindPrefixedCountNode  NodeKind = "prefixedCountNode"
	NodeKindRemainderCountNode NodeKind = "remainderCountNode"

	// Discriminator node kinds
	NodeKindConstantDiscriminator NodeKind = "constantDiscriminatorNode"
	NodeKindFieldDiscriminator    NodeKind = "fieldDiscriminatorNode"
	NodeKindSizeDiscriminator     NodeKind = "sizeDiscriminatorNode"

	// Link node kinds
	NodeKindAccountLink             NodeKind = "accountLinkNode"
	NodeKindDefinedTypeLink         NodeKind = "definedTypeLinkNode"
	NodeKindInstructionLink         NodeKind = "instructionLinkNode"
	NodeKindInstructionAccountLink  NodeKind = "instructionAccountLinkNode"
	NodeKindInstructionArgumentLink NodeKind = "instructionArgumentLinkNode"
	NodeKindPdaLink                 NodeKind = "pdaLinkNode"
	NodeKindProgramLink             NodeKind = "programLinkNode"

	// Additional type node kinds
	NodeKindAmountType   NodeKind = "amountTypeNode"
	NodeKindDateTimeType NodeKind = "dateTimeTypeNode"
	//NodeKindFixedSizeType       NodeKind = "fixedSizeTypeNode"
	//NodeKindHiddenPrefixType    NodeKind = "hiddenPrefixTypeNode"
	//NodeKindHiddenSuffixType    NodeKind = "hiddenSuffixTypeNode"
	//NodeKindPreOffsetType       NodeKind = "preOffsetTypeNode"
	//NodeKindPostOffsetType      NodeKind = "postOffsetTypeNode"
	NodeKindRemainderOptionType NodeKind = "remainderOptionTypeNode"
	//NodeKindSentinelType        NodeKind = "sentinelTypeNode"
	NodeKindSolAmountType      NodeKind = "solAmountTypeNode"
	NodeKindZeroableOptionType NodeKind = "zeroableOptionTypeNode"

	// Additional value node kinds
	NodeKindAccountBumpValue NodeKind = "accountBumpValueNode"
	NodeKindConditionalValue NodeKind = "conditionalValueNode"
	NodeKindPdaValue         NodeKind = "pdaValueNode"
	NodeKindPdaSeedValue     NodeKind = "pdaSeedValueNode"
	NodeKindResolverValue    NodeKind = "resolverValueNode"
	NodeKindTupleValue       NodeKind = "tupleValueNode"

	// Contextual value node kinds
	NodeKindAccountValue   NodeKind = "accountValueNode"
	NodeKindArgumentValue  NodeKind = "argumentValueNode"
	NodeKindIdentityValue  NodeKind = "identityValueNode"
	NodeKindPayerValue     NodeKind = "payerValueNode"
	NodeKindProgramIdValue NodeKind = "programIdValueNode"

	NodeKindMapValue      NodeKind = "mapValueNode"
	NodeKindMapEntryValue NodeKind = "mapEntryValueNode"
	NodeKindSetValue      NodeKind = "setValueNode"
	NodeKindEnumValue     NodeKind = "enumValueNode"
)
