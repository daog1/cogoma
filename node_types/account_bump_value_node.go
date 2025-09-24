package node_types

import (
	"encoding/json"
	"fmt"
)

// AccountBumpValueNode represents an account bump value for PDAs
type AccountBumpValueNode struct {
	BaseJSONNode
	Name string `json:"name"`
}

// NewAccountBumpValueNode creates a new AccountBumpValueNode
func NewAccountBumpValueNode(name string) *AccountBumpValueNode {
	return &AccountBumpValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindAccountBumpValue},
		},
		Name: name,
	}
}

// Clone creates a deep copy of the AccountBumpValueNode
func (a *AccountBumpValueNode) Clone() Node {
	return NewAccountBumpValueNode(a.Name)
}

// Validate checks if the AccountBumpValueNode is valid
func (a *AccountBumpValueNode) Validate() error {
	if err := a.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if a.Name == "" {
		return fmt.Errorf("account bump value name cannot be empty")
	}

	return nil
}

// GetName returns the name of the account bump value
func (a *AccountBumpValueNode) GetName() string {
	return a.Name
}

// ToJSON serializes the AccountBumpValueNode to JSON
func (a *AccountBumpValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(a.kind),
		"name": a.Name,
	}
	return json.Marshal(data)
}
