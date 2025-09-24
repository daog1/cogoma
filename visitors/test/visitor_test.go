package visitors_test

import (
	"testing"

	"github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/visitors"
)

func TestVisitor(t *testing.T) {
	// Create test nodes
	prog := node_types.NewProgramNodeBuilder("testProgram", "testPublicKey", "1.0.0").Build()

	acc := node_types.Account("testAccount", nil)

	// Test BaseVisitor
	visitor := visitors.NewBaseVisitor(func(node node_types.Node) string {
		return string(node.Kind())
	})

	result := visitor.Visit(prog)
	if result != string(node_types.NodeKindProgram) {
		t.Errorf("BaseVisitor failed, expected %s, got %s", node_types.NodeKindProgram, result)
	}

	// Test StaticVisitor
	staticVisitor := visitors.StaticVisitor(func(node node_types.Node) string {
		return "static: " + string(node.Kind())
	}, []node_types.NodeKind{node_types.NodeKindProgram, node_types.NodeKindAccount})

	staticResult := staticVisitor.Visit(acc)
	if staticResult != "static: "+string(node_types.NodeKindAccount) {
		t.Errorf("StaticVisitor failed, expected %s, got %s", "static: "+string(node_types.NodeKindAccount), staticResult)
	}

	// Test VoidVisitor
	voidVisitor := visitors.VoidVisitor()
	voidResult := voidVisitor.Visit(prog)
	_ = voidResult // Use the result to avoid unused variable error

	// Test IdentityVisitor
	identityVisitor := visitors.IdentityVisitor([]node_types.NodeKind{node_types.NodeKindProgram, node_types.NodeKindAccount})
	identityResult := identityVisitor.Visit(acc)
	if identityResult != acc {
		t.Error("IdentityVisitor failed, expected same node")
	}

	// Test NonNullableIdentityVisitor
	nonNullableIdentityVisitor := visitors.NonNullableIdentityVisitor([]node_types.NodeKind{node_types.NodeKindProgram, node_types.NodeKindAccount})
	nonNullableIdentityResult := nonNullableIdentityVisitor.Visit(prog)
	if *nonNullableIdentityResult != prog {
		t.Error("NonNullableIdentityVisitor failed, expected same node")
	}

	// Test GetVisitFunctionName
	funcName, err := visitors.GetVisitFunctionName(node_types.NodeKindProgram)
	if err != nil {
		t.Errorf("GetVisitFunctionName failed with error: %v", err)
	}

	if funcName != "VisitProgram" {
		t.Errorf("GetVisitFunctionName failed, expected VisitProgram, got %s", funcName)
	}
}
