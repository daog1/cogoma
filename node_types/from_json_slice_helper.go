package node_types

import (
	//"fmt"
	"reflect"

	"github.com/bytedance/sonic/ast"
)

// handleSliceField handles setting slice fields from JSON array values
func handleSliceField(field reflect.Value, jsonValue *ast.Node) {
	// Get the element type of the slice
	elemType := field.Type().Elem()

	// Try to get the array from JSON
	jsonArray, err := jsonValue.ArrayUseNode()
	if err != nil {
		return
	}

	// Create a new slice
	newSlice := reflect.MakeSlice(field.Type(), len(jsonArray), len(jsonArray))

	// Process each element based on its type
	for i, item := range jsonArray {
		//jsKind, _ := item.Get("kind").String()
		//fmt.Printf("handleSliceField %s %s\n", jsKind, elemType.Kind().String())
		// Handle different element types
		switch elemType.Kind() {
		case reflect.Interface:
			// For interface types, we need to determine the concrete type from JSON
			handleInterfaceSliceElement(newSlice.Index(i), &item)
		case reflect.Ptr:
			// For pointer types, we need to create a new instance and populate it
			handlePointerSliceElement(newSlice.Index(i), &item)
		case reflect.Struct:
			// For struct types, we need to create a new instance and populate it
			handleStructSliceElement(newSlice.Index(i), &item)
		default:
			// For other types, we might need special handling
			// For now, we'll skip them
		}
	}

	field.Set(newSlice)
}

// handleInterfaceSliceElement handles setting an interface slice element
func handleInterfaceSliceElement(field reflect.Value, jsonValue *ast.Node) {
	// For interface types, we delegate to FromJSONNode to determine the concrete type
	if node, err := FromJSONNodeInterface(field, jsonValue); err == nil {
		// Check if the created node is assignable to the interface field
		if node != nil && reflect.TypeOf(node).AssignableTo(field.Type()) {
			field.Set(reflect.ValueOf(node))
		}
	}
}

// handlePointerSliceElement handles setting a pointer slice element
func handlePointerSliceElement(field reflect.Value, jsonValue *ast.Node) {
	// For pointer types, we need to create a new instance of the pointed type
	elemType := field.Type().Elem()
	//kindName, _ := jsonValue.Get("kind").String()
	// Create a new instance of the pointed type
	//fmt.Printf("handlePointerSliceElement %s\n", kindName)
	newValue := reflect.New(elemType)
	field.Set(newValue)

	// Populate the fields of the new instance
	populateAnyNodeFields(newValue.Interface().(Node), jsonValue)
}

// handleStructSliceElement handles setting a struct slice element
func handleStructSliceElement(field reflect.Value, jsonValue *ast.Node) {
	// For struct types, we need to create a new instance and populate it
	//elemType := field.Type()
	//newValue := reflect.New(elemType).Elem() // Create a new struct value
	//field.Set(newValue)
	if node, err := FromJSONNodeInterface(field, jsonValue); err == nil {
		val := reflect.ValueOf(node)
		if val.Kind() == reflect.Ptr && field.Kind() != reflect.Ptr {
			field.Set(val.Elem())
		} else {
			field.Set(val)
		}
		// Check if the created node is assignable to the interface field
		/*if node != nil && reflect.TypeOf(node).AssignableTo(field.Type()) {
			field.Set(reflect.ValueOf(node))
		} else {
			newValue := reflect.New(field.Type()).Elem()
			newValue = *node
			field.Set(newValue)
		}*/

	}

	// Populate the fields of the new instance
	//populateAnyNodeFields(field.Addr().Interface().(Node), jsonValue)
}
