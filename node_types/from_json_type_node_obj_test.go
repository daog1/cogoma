package node_types

import (
	"testing"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
)

/*
func TestFromJSONTypeNodeObj_NumberType(t *testing.T) {
	jsonStr := `{"format": "u32", "endian": "le"}`

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get([]byte(jsonStr))
	assert.NoError(t, err)

	// Create a new NumberTypeNode
	numberNode := &NumberTypeNode{}

	// Use FromJSONTypeNodeObj to populate the fields
	populatedNode := FromJSONTypeNodeObj(numberNode, &jsonNode)

	// Check the values
	assert.Equal(t, NumberFormatU32, populatedNode.Format)
	assert.Equal(t, EndiannessLittleEndian, populatedNode.Endian)
}

func TestFromJSONTypeNodeObj_StringType(t *testing.T) {
	jsonStr := `{"encoding": "utf8"}`

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get([]byte(jsonStr))
	assert.NoError(t, err)

	// Create a new StringTypeNode
	stringNode := &StringTypeNode{}

	// Use FromJSONTypeNodeObj to populate the fields
	populatedNode := FromJSONTypeNodeObj(stringNode, &jsonNode)

	// Check the values
	assert.Equal(t, BytesEncodingUtf8, populatedNode.Encoding)
}*/

func TestPopulateAnyNodeFields_EmbeddedAnonymousStruct(t *testing.T) {
	jsonStr := `{"kind": "definedTypeLinkNode", "name": "TestType"}`
	jsonNode, _ := sonic.Get([]byte(jsonStr))
	linkNode := &DefinedTypeLinkNode{}
	populateAnyNodeFields(linkNode, &jsonNode)
	assert.Equal(t, "TestType", linkNode.Name)
	//print(linkNode.Name)
}
