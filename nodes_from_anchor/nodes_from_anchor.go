package nodesfromanchor

import (
	"github.com/bytedance/sonic"
	node_types "github.com/daog1/cogoma/node_types"
	v00 "github.com/daog1/cogoma/nodes_from_anchor/v00"
	v01 "github.com/daog1/cogoma/nodes_from_anchor/v01"
)

// AnchorIdl represents either v0.0 or v0.1 Anchor IDL
type AnchorIdl interface{}

// RootNodeFromAnchor converts an Anchor IDL to a Cogoma RootNode
func RootNodeFromAnchor(idl []byte) (*node_types.RootNode, error) {
	// First, unmarshal to determine the version
	var rawIdl map[string]interface{}
	if err := sonic.Unmarshal(idl, &rawIdl); err != nil {
		return nil, err
	}

	// Check if it's v0.1 by looking for metadata.spec
	if metadata, ok := rawIdl["metadata"].(map[string]interface{}); ok {
		if spec, ok := metadata["spec"].(string); ok && spec == "0.1.0" {
			return v01.RootNodeFromAnchorV01(idl)
		}
	}

	// Default to v0.0 for KLend and other IDLs that don't have metadata.spec
	// Both v0.0 and v0.1 packages can handle the same IDL structures
	return v00.RootNodeFromAnchorV00(idl)
}
