package test

import (
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// Helper function to create program with defined types
func createProgramWithTypes(types ...*node_types.ConcreteDefinedTypeNode) *node_types.ConcreteProgramNode {
	program := node_types.NewConcreteProgramNode("testProgram", "11111111111111111111111111111112", "0.1.0")
	for _, t := range types {
		program = program.AddDefinedType(t)
	}
	return program
}

// Helper function to setup visitor with program context
func setupVisitorWithProgram(program *node_types.ConcreteProgramNode) *visitors.RenderVisitor {
	visitor := visitors.NewRenderVisitor(&common.RenderOptions{}, zap.NewNop())
	_ = visitor.VisitProgram(program)
	return visitor
}

// TestNestedStructWithEnum tests a struct containing an enum field
func TestNestedStructWithEnum(t *testing.T) {
	// Create UserRole enum
	userRoleEnum := node_types.Enum(
		node_types.EnumEmpty("admin"),
		node_types.EnumEmpty("moderator"),
		node_types.EnumEmpty("user"),
	)
	userRoleNode := node_types.DefinedType("userRole", userRoleEnum)

	// Create User struct with nested enum
	userStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("role", node_types.NewDefinedTypeLinkNode("userRole")),
		node_types.Field("active", node_types.Boolean()),
	)
	userNode := node_types.DefinedType("user", userStruct)

	// Setup program and visitor
	program := createProgramWithTypes(userRoleNode, userNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code for both types
	userRoleRenderMap := visitor.VisitDefinedType(userRoleNode)
	userRenderMap := visitor.VisitDefinedType(userNode)

	// Combine render maps
	fileRenderMap := userRoleRenderMap.(*visitors.FileRenderMap).MergeWith(userRenderMap.(*visitors.FileRenderMap))

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test nested struct with enum rendering
	t.Run("RendersNestedStructWithEnum", func(t *testing.T) {
		// Check for User class
		if err := validator.HasClass("types/user.py", "User"); err != nil {
			t.Error(err)
		}

		// Check for UserRole enum union type
		if err := validator.Contains("types/userRole.py", "UserRoleKind = typing.Union["); err != nil {
			t.Error(err)
		}

		// Check role field uses correct enum type
		if err := validator.Contains("types/user.py", "role: userRole.UserRoleKind"); err != nil {
			t.Error(err)
		}

		// Check enum methods are called correctly in from_decoded
		if err := validator.Contains("types/user.py", "role=userRole.from_decoded(obj[\"role\"])"); err != nil {
			t.Error(err)
		}

		// Check enum methods are called correctly in to_encodable
		if err := validator.Contains("types/user.py", "role\": self.role.to_encodable()"); err != nil {
			t.Error(err)
		}

		// Check enum methods are called correctly in to_json
		if err := validator.Contains("types/user.py", "role\": self.role.to_json()"); err != nil {
			t.Error(err)
		}

		// Check enum methods are called correctly in from_json
		if err := validator.Contains("types/user.py", "role=userRole.from_json(obj[\"role\"])"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/user.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/userRole.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestStructContainingStruct tests a struct that contains another struct
func TestStructContainingStruct(t *testing.T) {
	// Create Address struct
	addressStruct := node_types.Struct(
		node_types.Field("street", node_types.Utf8String()),
		node_types.Field("city", node_types.Utf8String()),
		node_types.Field("zipCode", node_types.U32()),
	)
	addressNode := node_types.DefinedType("address", addressStruct)

	// Create Person struct containing Address
	personStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("age", node_types.U8()),
		node_types.Field("address", node_types.NewDefinedTypeLinkNode("address")),
	)
	personNode := node_types.DefinedType("person", personStruct)

	// Setup program and visitor
	program := createProgramWithTypes(addressNode, personNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code for both types
	addressRenderMap := visitor.VisitDefinedType(addressNode)
	personRenderMap := visitor.VisitDefinedType(personNode)

	// Combine render maps
	fileRenderMap := addressRenderMap.(*visitors.FileRenderMap).MergeWith(personRenderMap.(*visitors.FileRenderMap))

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test struct containing struct rendering
	t.Run("RendersStructContainingStruct", func(t *testing.T) {
		// Check for Address class
		if err := validator.HasClass("types/address.py", "Address"); err != nil {
			t.Error(err)
		}

		// Check for Person class
		if err := validator.HasClass("types/person.py", "Person"); err != nil {
			t.Error(err)
		}

		// Check address field uses correct struct type
		if err := validator.Contains("types/person.py", "address: address.Address"); err != nil {
			t.Error(err)
		}

		// Check struct methods are called correctly in from_decoded
		if err := validator.Contains("types/person.py", "address=address.from_decoded(obj[\"address\"])"); err != nil {
			t.Error(err)
		}

		// Check struct methods are called correctly in to_encodable
		if err := validator.Contains("types/person.py", "address\": self.address.to_encodable()"); err != nil {
			t.Error(err)
		}

		// Check struct methods are called correctly in to_json
		if err := validator.Contains("types/person.py", "address\": self.address.to_json()"); err != nil {
			t.Error(err)
		}

		// Check struct methods are called correctly in from_json
		if err := validator.Contains("types/person.py", "address=address.from_json(obj[\"address\"])"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/address.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/person.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestArrayTypes tests arrays of different types
func TestArrayTypes(t *testing.T) {
	// Create Item struct for array testing
	itemStruct := node_types.Struct(
		node_types.Field("id", node_types.U32()),
		node_types.Field("value", node_types.Utf8String()),
	)
	itemNode := node_types.DefinedType("item", itemStruct)

	// Create Inventory struct with arrays
	inventoryStruct := node_types.Struct(
		node_types.Field("items", node_types.NewArrayTypeNode(node_types.NewDefinedTypeLinkNode("item"), node_types.NewFixedCountNode(10))),
		node_types.Field("scores", node_types.NewArrayTypeNode(node_types.U8(), node_types.NewFixedCountNode(5))),
		node_types.Field("tags", node_types.NewArrayTypeNode(node_types.Utf8String(), nil)), // Variable size
	)
	inventoryNode := node_types.DefinedType("inventory", inventoryStruct)

	// Setup program and visitor
	program := createProgramWithTypes(itemNode, inventoryNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code
	itemRenderMap := visitor.VisitDefinedType(itemNode)
	inventoryRenderMap := visitor.VisitDefinedType(inventoryNode)

	// Combine render maps
	fileRenderMap := itemRenderMap.(*visitors.FileRenderMap).MergeWith(inventoryRenderMap.(*visitors.FileRenderMap))

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test array rendering
	t.Run("RendersArrays", func(t *testing.T) {
		// Check for Item class
		if err := validator.HasClass("types/item.py", "Item"); err != nil {
			t.Error(err)
		}

		// Check for Inventory class
		if err := validator.HasClass("types/inventory.py", "Inventory"); err != nil {
			t.Error(err)
		}

		// Check array field types
		if err := validator.Contains("types/inventory.py", "items: list[item.Item]"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/inventory.py", "scores: list[int]"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/inventory.py", "tags: list[str]"); err != nil {
			t.Error(err)
		}

		// Check array method calls in from_decoded
		if err := validator.Contains("types/inventory.py", "items=list(map(lambda item: item.from_decoded(item), obj[\"items\"]))"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/item.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/inventory.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestOptionalTypes tests optional/nullable types
func TestOptionalTypes(t *testing.T) {
	// Create Profile struct with optional fields
	profileStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("email", node_types.NewOptionTypeNode(node_types.Utf8String())),
		node_types.Field("age", node_types.NewOptionTypeNode(node_types.U8())),
	)
	profileNode := node_types.DefinedType("profile", profileStruct)

	// Setup program and visitor
	program := createProgramWithTypes(profileNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code
	renderMap := visitor.VisitDefinedType(profileNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test optional type rendering
	t.Run("RendersOptionalTypes", func(t *testing.T) {
		// Check for Profile class
		if err := validator.HasClass("types/profile.py", "Profile"); err != nil {
			t.Error(err)
		}

		// Check optional field types
		if err := validator.Contains("types/profile.py", "email: typing.Optional[str]"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/profile.py", "age: typing.Optional[int]"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/profile.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestComplexEnumVariants tests enums with complex variants
func TestComplexEnumVariants(t *testing.T) {
	// Create complex enum with struct variants
	complexEnum := node_types.Enum(
		node_types.EnumEmpty("none"),
		node_types.NewEnumTupleVariantTypeNode("single", node_types.NewTupleTypeNode(node_types.U32())),
		node_types.NewEnumStructVariantTypeNode("full", node_types.Struct(
			node_types.Field("id", node_types.U32()),
			node_types.Field("name", node_types.Utf8String()),
		)),
	)
	complexNode := node_types.DefinedType("complexType", complexEnum)

	// Setup program and visitor
	program := createProgramWithTypes(complexNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code
	renderMap := visitor.VisitDefinedType(complexNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test complex enum rendering
	t.Run("RendersComplexEnum", func(t *testing.T) {
		// Check for enum union type
		if err := validator.Contains("types/complexType.py", "ComplexTypeKind = typing.Union["); err != nil {
			t.Error(err)
		}

		// Check for different variant types
		if err := validator.HasClass("types/complexType.py", "None"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/complexType.py", "Single"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/complexType.py", "Full"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/complexType.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestDeepNesting tests deeply nested structures
func TestDeepNesting(t *testing.T) {
	// Create deeply nested structure: Company -> Department -> Employee -> Address
	addressStruct := node_types.Struct(
		node_types.Field("street", node_types.Utf8String()),
		node_types.Field("city", node_types.Utf8String()),
	)
	addressNode := node_types.DefinedType("address", addressStruct)

	employeeStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("address", node_types.NewDefinedTypeLinkNode("address")),
	)
	employeeNode := node_types.DefinedType("employee", employeeStruct)

	departmentStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("employees", node_types.NewArrayTypeNode(node_types.NewDefinedTypeLinkNode("employee"), nil)),
	)
	departmentNode := node_types.DefinedType("department", departmentStruct)

	companyStruct := node_types.Struct(
		node_types.Field("name", node_types.Utf8String()),
		node_types.Field("departments", node_types.NewArrayTypeNode(node_types.NewDefinedTypeLinkNode("department"), nil)),
	)
	companyNode := node_types.DefinedType("company", companyStruct)

	// Setup program and visitor
	program := createProgramWithTypes(addressNode, employeeNode, departmentNode, companyNode)
	visitor := setupVisitorWithProgram(program)

	// Generate code for all types
	addressRenderMap := visitor.VisitDefinedType(addressNode)
	employeeRenderMap := visitor.VisitDefinedType(employeeNode)
	departmentRenderMap := visitor.VisitDefinedType(departmentNode)
	companyRenderMap := visitor.VisitDefinedType(companyNode)

	// Combine all render maps
	fileRenderMap := addressRenderMap.(*visitors.FileRenderMap).
		MergeWith(employeeRenderMap.(*visitors.FileRenderMap)).
		MergeWith(departmentRenderMap.(*visitors.FileRenderMap)).
		MergeWith(companyRenderMap.(*visitors.FileRenderMap))

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test deep nesting rendering
	t.Run("RendersDeepNesting", func(t *testing.T) {
		// Check all classes exist
		if err := validator.HasClass("types/address.py", "Address"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/employee.py", "Employee"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/department.py", "Department"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("types/company.py", "Company"); err != nil {
			t.Error(err)
		}

		// Check nested type references
		if err := validator.Contains("types/employee.py", "address: address.Address"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/department.py", "employees: list[employee.Employee]"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/company.py", "departments: list[department.Department]"); err != nil {
			t.Error(err)
		}

		// Check method calls work through nesting
		if err := validator.Contains("types/employee.py", "address=address.from_decoded(obj[\"address\"])"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("types/department.py", "employees=list(map(lambda item: employee.from_decoded(item), obj[\"employees\"]))"); err != nil {
			t.Error(err)
		}
	})

	// Test Python syntax validation
	t.Run("PythonSyntax", func(t *testing.T) {
		if err := validator.IsValidPython("types/address.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/employee.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/department.py"); err != nil {
			t.Error(err)
		}
		if err := validator.IsValidPython("types/company.py"); err != nil {
			t.Error(err)
		}
	})
}
