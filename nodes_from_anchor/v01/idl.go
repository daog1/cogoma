package v01

// IdlV01 represents an Anchor IDL v0.1
type IdlV01 struct {
	Accounts     []IdlV01Account     `json:"accounts,omitempty"`
	Address      string              `json:"address"`
	Constants    []IdlV01Const       `json:"constants,omitempty"`
	Docs         []string            `json:"docs,omitempty"`
	Errors       []IdlV01ErrorCode   `json:"errors,omitempty"`
	Events       []IdlV01Event       `json:"events,omitempty"`
	Instructions []IdlV01Instruction `json:"instructions"`
	Metadata     IdlV01Metadata      `json:"metadata"`
	Types        []IdlV01TypeDef     `json:"types,omitempty"`
}

type IdlV01Metadata struct {
	Contact       *string              `json:"contact,omitempty"`
	Dependencies  []IdlV01Dependency    `json:"dependencies,omitempty"`
	Deployments   *IdlV01Deployments   `json:"deployments,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Name          string               `json:"name"`
	Repository    *string              `json:"repository,omitempty"`
	Spec          string               `json:"spec"`
	Version       string               `json:"version"`
}

type IdlV01Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type IdlV01Deployments struct {
	Devnet   *string `json:"devnet,omitempty"`
	Localnet *string `json:"localnet,omitempty"`
	Mainnet  *string `json:"mainnet,omitempty"`
	Testnet  *string `json:"testnet,omitempty"`
}

type IdlV01Instruction struct {
	Accounts     []interface{} `json:"accounts"` // Either IdlV01InstructionAccount or IdlV01InstructionAccounts
	Args         []IdlV01Field `json:"args"`
	Discriminator []int        `json:"discriminator"`
	Docs         []string      `json:"docs,omitempty"`
	Name         string        `json:"name"`
	Returns      interface{}   `json:"returns,omitempty"`
}

type IdlV01InstructionAccountItem interface{}

type IdlV01InstructionAccount struct {
	Address   *string   `json:"address,omitempty"`
	Docs      []string  `json:"docs,omitempty"`
	Name      string    `json:"name"`
	Optional  *bool     `json:"optional,omitempty"`
	Pda       *IdlV01Pda `json:"pda,omitempty"`
	Relations []string  `json:"relations,omitempty"`
	Signer    *bool     `json:"signer,omitempty"`
	Writable  *bool     `json:"writable,omitempty"`
}

type IdlV01InstructionAccounts struct {
	Accounts []IdlV01InstructionAccount `json:"accounts"`
	Name     string                     `json:"name"`
}

type IdlV01Pda struct {
	Program *interface{} `json:"program,omitempty"`
	Seeds   []interface{} `json:"seeds"` // IdlV01Seed
}

type IdlV01Seed interface{}

type IdlV01SeedConst struct {
	Kind  string `json:"kind"`
	Value []int  `json:"value"`
}

type IdlV01SeedArg struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

type IdlV01SeedAccount struct {
	Account *string `json:"account,omitempty"`
	Kind    string  `json:"kind"`
	Path    string  `json:"path"`
}

type IdlV01Account struct {
	Discriminator []int       `json:"discriminator"`
	Name          string      `json:"name"`
	Type          interface{} `json:"type,omitempty"`
}

type IdlV01Event struct {
	Discriminator []int  `json:"discriminator"`
	Name          string `json:"name"`
}

type IdlV01Const struct {
	Name  string      `json:"name"`
	Type  interface{} `json:"type"`
	Value string      `json:"value"`
}

type IdlV01ErrorCode struct {
	Code int     `json:"code"`
	Msg  *string `json:"msg,omitempty"`
	Name string  `json:"name"`
}

type IdlV01Field struct {
	Docs []string    `json:"docs,omitempty"`
	Name string      `json:"name"`
	Type interface{} `json:"type"`
}

type IdlV01TypeDef struct {
	Docs         []string           `json:"docs,omitempty"`
	Generics     []interface{}      `json:"generics,omitempty"` // IdlV01TypeDefGeneric
	Name         string             `json:"name"`
	Repr         interface{}        `json:"repr,omitempty"` // IdlV01Repr
	Serialization *string           `json:"serialization,omitempty"`
	Type         IdlV01TypeDefTy    `json:"type"`
}

type IdlV01Serialization string

const (
	Borsh          IdlV01Serialization = "borsh"
	Bytemuck       IdlV01Serialization = "bytemuck"
	Bytemuckunsafe IdlV01Serialization = "bytemuckunsafe"
)

type IdlV01Repr interface{}

type IdlV01ReprRust struct {
	Kind   string `json:"kind"`
	Align  *int   `json:"align,omitempty"`
	Packed *bool  `json:"packed,omitempty"`
}

type IdlV01ReprC struct {
	Kind   string `json:"kind"`
	Align  *int   `json:"align,omitempty"`
	Packed *bool  `json:"packed,omitempty"`
}

type IdlV01ReprTransparent struct {
	Kind string `json:"kind"`
}

type IdlV01TypeDefGeneric interface{}

type IdlV01TypeDefGenericType struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

type IdlV01TypeDefGenericConst struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type IdlV01TypeDefTy interface{}

type IdlV01TypeDefTyStruct struct {
	Fields *interface{} `json:"fields,omitempty"` // IdlV01DefinedFields
	Kind   string       `json:"kind"`
}

type IdlV01TypeDefTyEnum struct {
	Kind     string                `json:"kind"`
	Variants []IdlV01EnumVariant   `json:"variants"`
}

type IdlV01TypeDefTyAlias struct {
	Kind  string      `json:"kind"`
	Value interface{} `json:"value"`
}

type IdlV01TypeDefTyType struct {
	Alias interface{} `json:"alias"`
	Kind  string      `json:"kind"`
}

type IdlV01EnumVariant struct {
	Fields interface{} `json:"fields,omitempty"` // IdlV01DefinedFields
	Name   string      `json:"name"`
}

type IdlV01DefinedFields interface{}

type IdlV01DefinedFieldsNamed []IdlV01Field

type IdlV01DefinedFieldsTuple []interface{}

type IdlV01ArrayLen interface{}

type IdlV01ArrayLenGeneric struct {
	Generic string `json:"generic"`
}

type IdlV01ArrayLenValue int

type IdlV01GenericArg interface{}

type IdlV01GenericArgType struct {
	Kind string      `json:"kind"`
	Type interface{} `json:"type"`
}

type IdlV01GenericArgConst struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type IdlV01Type interface{}

type IdlV01TypeUnsignedInteger string
type IdlV01TypeSignedInteger string
type IdlV01TypeInteger interface{}
type IdlV01TypeDecimals string
type IdlV01TypeNumber interface{}

type IdlV01TypeOption struct {
	Option interface{} `json:"option"`
}

type IdlV01TypeCOption struct {
	Coption interface{} `json:"coption"`
}

type IdlV01TypeVec struct {
	Vec interface{} `json:"vec"`
}

type IdlV01TypeArray struct {
	Array [2]interface{} `json:"array"` // [IdlV01Type, IdlV01ArrayLen]
}

type IdlV01TypeDefined struct {
	Defined struct {
		Generics *[]interface{} `json:"generics,omitempty"` // IdlV01GenericArg
		Name     string         `json:"name"`
	} `json:"defined"`
}

type IdlV01TypeGeneric struct {
	Generic string `json:"generic"`
}

const (
	U8       IdlV01TypeUnsignedInteger = "u8"
	U16      IdlV01TypeUnsignedInteger = "u16"
	U32      IdlV01TypeUnsignedInteger = "u32"
	U64      IdlV01TypeUnsignedInteger = "u64"
	U128     IdlV01TypeUnsignedInteger = "u128"
	ShortU16 IdlV01TypeUnsignedInteger = "shortU16"
)

const (
	I8   IdlV01TypeSignedInteger = "i8"
	I16  IdlV01TypeSignedInteger = "i16"
	I32  IdlV01TypeSignedInteger = "i32"
	I64  IdlV01TypeSignedInteger = "i64"
	I128 IdlV01TypeSignedInteger = "i128"
)

const (
	F32 IdlV01TypeDecimals = "f32"
	F64 IdlV01TypeDecimals = "f64"
)

const (
	Bool     = "bool"
	Bytes    = "bytes"
	PublicKey = "pubkey"
	String   = "string"
)