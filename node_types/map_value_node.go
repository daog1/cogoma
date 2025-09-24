package node_types

import (
	"encoding/json"
	"fmt"
)

// MapValueNode represents a map value
type MapValueNode struct {
	BaseValueNode
	Entries []MapEntryValueNode `json:"entries"`
}

// MapEntryValueNode represents a key-value pair in a map
type MapEntryValueNode struct {
	BaseJSONNode
	Key   ValueNode `json:"key"`
	Value ValueNode `json:"value"`
}

func NewMapValueNode(mapType TypeNode, entries ...MapEntryValueNode) *MapValueNode {
	return &MapValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindMapValue},
			},
			valueType: mapType,
		},
		Entries: entries,
	}
}

func NewMapEntryValueNode(key, value ValueNode) *MapEntryValueNode {
	return &MapEntryValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindMapEntryValue},
		},
		Key:   key,
		Value: value,
	}
}

// Kind returns the kind of the node
func (m *MapEntryValueNode) Kind() NodeKind {
	return m.kind
}

// Clone creates a deep copy of the MapEntryValueNode
func (m *MapEntryValueNode) Clone() Node {
	return NewMapEntryValueNode(m.Key.Clone().(ValueNode), m.Value.Clone().(ValueNode))
}

// Validate validates the MapEntryValueNode
func (m *MapEntryValueNode) Validate() error {
	if err := m.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if m.Key == nil {
		return fmt.Errorf("map entry key cannot be nil")
	}

	if err := m.Key.Validate(); err != nil {
		return fmt.Errorf("invalid map entry key: %w", err)
	}

	if m.Value == nil {
		return fmt.Errorf("map entry value cannot be nil")
	}

	if err := m.Value.Validate(); err != nil {
		return fmt.Errorf("invalid map entry value: %w", err)
	}

	return nil
}

// Children returns the child nodes of the MapEntryValueNode
func (m *MapEntryValueNode) Children() []Node {
	return []Node{m.Key, m.Value}
}

// ToJSON serializes the MapEntryValueNode to JSON
func (m *MapEntryValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(m.kind),
		"key":   m.Key,
		"value": m.Value,
	}
	return json.Marshal(data)
}

func (m *MapValueNode) GetValue() interface{} {
	entryMap := make(map[interface{}]interface{})
	for _, entry := range m.Entries {
		entryMap[entry.Key.GetValue()] = entry.Value.GetValue()
	}
	return entryMap
}

func (m *MapValueNode) Clone() Node {
	clonedEntries := make([]MapEntryValueNode, len(m.Entries))
	for i, entry := range m.Entries {
		clonedEntries[i] = *NewMapEntryValueNode(entry.Key.Clone().(ValueNode), entry.Value.Clone().(ValueNode))
	}
	return NewMapValueNode(m.valueType, clonedEntries...)
}

func (m *MapValueNode) Validate() error {
	if err := m.BaseValueNode.Validate(); err != nil {
		return err
	}

	for i, entry := range m.Entries {
		if entry.Key == nil {
			return fmt.Errorf("map entry key at index %d cannot be nil", i)
		}
		if entry.Value == nil {
			return fmt.Errorf("map entry value at index %d cannot be nil", i)
		}
		if err := entry.Key.Validate(); err != nil {
			return fmt.Errorf("invalid map entry key at index %d: %w", i, err)
		}
		if err := entry.Value.Validate(); err != nil {
			return fmt.Errorf("invalid map entry value at index %d: %w", i, err)
		}
	}

	return nil
}

func (m *MapValueNode) Children() []Node {
	children := make([]Node, 0, len(m.Entries)*2)
	for _, entry := range m.Entries {
		children = append(children, entry.Key)
		children = append(children, entry.Value)
	}
	return children
}

func (m *MapValueNode) AddEntry(entry *MapEntryValueNode) *MapValueNode {
	m.Entries = append(m.Entries, *entry)
	return m
}

func (m *MapValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(m.kind),
		"entries": m.Entries,
	}
	return json.Marshal(data)
}
