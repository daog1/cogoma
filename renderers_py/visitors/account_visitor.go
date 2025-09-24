package visitors

import (
	"fmt"
	"strings"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/fragments"
	"go.uber.org/zap"
)

// VisitAccount implements the account node visitor
func (v *RenderVisitor) VisitAccount(node node_types.AccountNode) RenderMap {
	renderMap := NewFileRenderMap()

	// Create type manifest visitor for field processing
	typeManifestVisitor := NewTypeManifestVisitor(&TypeManifestOptions{
		ParentName:    string(node_types.ToPascalCase(node.GetName())),
		GetImportFrom: DefaultGetImportFrom,
		ProgramNode:   v.programNode, // Pass program node for type resolution
		Logger:        v.logger,
	})

	// Extract fields from the account data if it's a struct
	var fieldsPy fragments.PyFragment
	var layoutFields fragments.Fragment
	var fieldsDecode fragments.Fragment
	var fieldsToJSONEncodable fragments.Fragment
	var fieldsToJSON fragments.Fragment
	var fieldsFromJSON fragments.Fragment

	if structNode, ok := node.GetData().(*node_types.StructTypeNode); ok {
		// Process fields using fragments
		var processedFields []fragments.ProcessedField
		for _, field := range structNode.Fields {
			// Skip discriminator field as it's handled separately
			if field.Name == "discriminator" {
				continue
			}

			fieldManifest, err := typeManifestVisitor.Visit(field.Type)
			if err != nil {
				// Log error but continue processing other fields
				v.logger.Warn("Failed to process field in account", zap.String("fieldName", field.Name), zap.String("accountName", string(node.GetName())), zap.Error(err))
				continue
			}

			processedFields = append(processedFields, fragments.ProcessedField{
				FieldName:  field.Name,
				PyType:     fieldManifest.PyType.Code,
				BorshType:  fieldManifest.BorshType.Code,
				PyJSONType: fieldManifest.PyJSONType.Code,
			})
		}

		// Use fragments to generate field definitions
		ctx := fragments.FieldContext{Fields: processedFields}
		fieldsPy = fragments.GetFieldsPy(ctx)

		// Generate other field fragments
		layoutFields = fragments.GetLayoutFields(ctx, "")
		fieldsDecode = fragments.GetFieldsDecode(ctx)
		fieldsToJSONEncodable = fragments.GetFieldsToJSONEncodable(ctx)
		fieldsToJSON = fragments.GetFieldsToJSON(ctx)
		fieldsFromJSON = fragments.GetFieldsFromJSON(ctx)
	}

	// Extract discriminator
	discriminatorInfo := v.extractDiscriminatorFromNodes(node.GetDiscriminators(), node)
	hasDiscriminator := discriminatorInfo != nil

	// Prepare template context
	context := map[string]interface{}{
		"accountName": string(node_types.ToPascalCase(node.GetName())),
		"fields_interface_params": map[string]interface{}{
			"renders": fieldsPy.Renders,
		},
		"imports":               fieldsPy.Imports,
		"discriminatorInfo":     discriminatorInfo,
		"hasDiscriminator":      hasDiscriminator,
		"layoutFields":          layoutFields.Code,
		"fieldsDecode":          fieldsDecode.Code,
		"fieldsToJSONEncodable": fieldsToJSONEncodable.Code,
		"fieldsToJSON":          fieldsToJSON.Code,
		"fieldsFromJSON":        fieldsFromJSON.Code,
	}

	// Add program address name
	programAddressName := "SYSTEM_PROGRAM_ADDRESS" // default fallback for system program
	if v.programNode != nil {
		programName := strings.ToUpper(string(v.programNode.GetName()))
		programAddressName = programName + "_PROGRAM_ADDRESS"
	}
	context["programAddressName"] = programAddressName

	// Render the account page
	fileName := string(node_types.ToCamelCase(node.GetName())) + ".py"
	return v.renderTemplate("accountsPage", context, "accounts/"+fileName, string(node.GetName()))

	return renderMap
}

// DiscriminatorInfo holds information about account discriminators
type DiscriminatorInfo struct {
	CombinedBytes   string
	Constants       map[string]string
	ConstantNames   []string
	ConstantDefs    []string
	CheckExpression string
	Size            int
}

// extractDiscriminatorFromNodes extracts discriminator from discriminator nodes
func (v *RenderVisitor) extractDiscriminatorFromNodes(discriminators []node_types.DiscriminatorNode, accountNode node_types.AccountNode) *DiscriminatorInfo {
	if len(discriminators) == 0 {
		return nil
	}

	info := &DiscriminatorInfo{
		Constants: make(map[string]string),
	}

	var combinedBytes []byte

	for _, disc := range discriminators {
		switch d := disc.(type) {
		case *node_types.FieldDiscriminatorNode:
			// Find the field with matching name in the account data
			if structNode, ok := accountNode.GetData().(*node_types.StructTypeNode); ok {
				for _, field := range structNode.Fields {
					if field.Name == d.Name && field.DefaultValue != nil {
						var bytes []byte
						if numberValue, ok := field.DefaultValue.(*node_types.NumberValueNode); ok {
							bytes = v.numberToBytes(numberValue.Number, numberValue.GetValueType().(*node_types.NumberTypeNode))
						} else if bytesValue, ok := field.DefaultValue.(*node_types.BytesValueNode); ok {
							if b, ok := bytesValue.GetValue().([]byte); ok {
								bytes = b
							}
						}
						if len(bytes) > 0 {
							constantName := d.Name
							info.Constants[constantName] = v.bytesToPythonLiteral(bytes)
							info.ConstantNames = append(info.ConstantNames, constantName)
							info.ConstantDefs = append(info.ConstantDefs, fmt.Sprintf("    %s: typing.ClassVar = %s", constantName, v.bytesToPythonLiteral(bytes)))
							combinedBytes = append(combinedBytes, bytes...)
						}
					}
				}
			}
		case *node_types.ConstantDiscriminatorNode:
			bytes := v.constantValueToBytes(&d.Constant)
			constantName := fmt.Sprintf("discriminator_%d", d.Offset)
			info.Constants[constantName] = v.bytesToPythonLiteral(bytes)
			info.ConstantNames = append(info.ConstantNames, constantName)
			info.ConstantDefs = append(info.ConstantDefs, fmt.Sprintf("    %s: typing.ClassVar = %s", constantName, v.bytesToPythonLiteral(bytes)))
			combinedBytes = append(combinedBytes, bytes...)
		}
	}

	info.CombinedBytes = v.bytesToPythonLiteral(combinedBytes)
	info.Size = len(combinedBytes)

	// Build check expression
	var checkParts []string
	for _, name := range info.ConstantNames {
		checkParts = append(checkParts, fmt.Sprintf("cls.%s", name))
	}
	info.CheckExpression = strings.Join(checkParts, "+")

	return info
}

// numberToBytes converts a number to bytes based on its type
func (v *RenderVisitor) numberToBytes(number float64, numberType *node_types.NumberTypeNode) []byte {
	var buf []byte
	switch numberType.Format {
	case node_types.NumberFormatU8:
		buf = make([]byte, 1)
		buf[0] = byte(uint8(number))
	case node_types.NumberFormatU16:
		buf = make([]byte, 2)
		if numberType.Endian == node_types.EndiannessLittleEndian {
			buf[0] = byte(uint16(number) & 0xFF)
			buf[1] = byte((uint16(number) >> 8) & 0xFF)
		} else {
			buf[1] = byte(uint16(number) & 0xFF)
			buf[0] = byte((uint16(number) >> 8) & 0xFF)
		}
	case node_types.NumberFormatU32:
		buf = make([]byte, 4)
		if numberType.Endian == node_types.EndiannessLittleEndian {
			buf[0] = byte(uint32(number) & 0xFF)
			buf[1] = byte((uint32(number) >> 8) & 0xFF)
			buf[2] = byte((uint32(number) >> 16) & 0xFF)
			buf[3] = byte((uint32(number) >> 24) & 0xFF)
		} else {
			buf[3] = byte(uint32(number) & 0xFF)
			buf[2] = byte((uint32(number) >> 8) & 0xFF)
			buf[1] = byte((uint32(number) >> 16) & 0xFF)
			buf[0] = byte((uint32(number) >> 24) & 0xFF)
		}
	case node_types.NumberFormatU64:
		buf = make([]byte, 8)
		if numberType.Endian == node_types.EndiannessLittleEndian {
			buf[0] = byte(uint64(number) & 0xFF)
			buf[1] = byte((uint64(number) >> 8) & 0xFF)
			buf[2] = byte((uint64(number) >> 16) & 0xFF)
			buf[3] = byte((uint64(number) >> 24) & 0xFF)
			buf[4] = byte((uint64(number) >> 32) & 0xFF)
			buf[5] = byte((uint64(number) >> 40) & 0xFF)
			buf[6] = byte((uint64(number) >> 48) & 0xFF)
			buf[7] = byte((uint64(number) >> 56) & 0xFF)
		} else {
			buf[7] = byte(uint64(number) & 0xFF)
			buf[6] = byte((uint64(number) >> 8) & 0xFF)
			buf[5] = byte((uint64(number) >> 16) & 0xFF)
			buf[4] = byte((uint64(number) >> 24) & 0xFF)
			buf[3] = byte((uint64(number) >> 32) & 0xFF)
			buf[2] = byte((uint64(number) >> 40) & 0xFF)
			buf[1] = byte((uint64(number) >> 48) & 0xFF)
			buf[0] = byte((uint64(number) >> 56) & 0xFF)
		}
	// Handle signed types and floats similarly
	default:
		// Default to u64 little endian
		buf = make([]byte, 8)
		buf[0] = byte(uint64(number) & 0xFF)
		buf[1] = byte((uint64(number) >> 8) & 0xFF)
		buf[2] = byte((uint64(number) >> 16) & 0xFF)
		buf[3] = byte((uint64(number) >> 24) & 0xFF)
		buf[4] = byte((uint64(number) >> 32) & 0xFF)
		buf[5] = byte((uint64(number) >> 40) & 0xFF)
		buf[6] = byte((uint64(number) >> 48) & 0xFF)
		buf[7] = byte((uint64(number) >> 56) & 0xFF)
	}
	return buf
}

// constantValueToBytes converts a constant value to bytes
func (v *RenderVisitor) constantValueToBytes(constant *node_types.ConstantValueNode) []byte {
	switch value := constant.Value.(type) {
	case *node_types.BytesValueNode:
		if bytes, ok := value.GetValue().([]byte); ok {
			return bytes
		}
		return []byte{}
	case *node_types.NumberValueNode:
		return v.numberToBytes(value.Number, value.GetValueType().(*node_types.NumberTypeNode))
	default:
		// Return empty bytes for unsupported types
		return []byte{}
	}
}

// bytesToPythonLiteral converts bytes to Python bytes literal string
func (v *RenderVisitor) bytesToPythonLiteral(bytes []byte) string {
	if len(bytes) == 0 {
		return "b\"\""
	}
	var parts []string
	for _, b := range bytes {
		parts = append(parts, fmt.Sprintf("\\x%02x", b))
	}
	return fmt.Sprintf("b\"%s\"", strings.Join(parts, ""))
}
