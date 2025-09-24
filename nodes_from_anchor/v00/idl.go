package v00

// IdlV00 represents an Anchor IDL v0.0
type IdlV00 struct {
	Accounts     []IdlV00AccountDef `json:"accounts,omitempty"`
	Constants    []IdlV00Constant   `json:"constants,omitempty"`
	Docs         []string           `json:"docs,omitempty"`
	Errors       []IdlV00ErrorCode  `json:"errors,omitempty"`
	Events       []IdlV00Event      `json:"events,omitempty"`
	Instructions []IdlV00Instruction `json:"instructions"`
	Metadata     interface{}        `json:"metadata,omitempty"`
	Name         string             `json:"name"`
	Types        []IdlV00TypeDef    `json:"types,omitempty"`
	Version      string             `json:"version"`
}

type IdlV00Metadata struct {
	Origin  string `json:"origin,omitempty"`
	Address string `json:"address,omitempty"`
}

type IdlV00Constant struct {
	Name  string      `json:"name"`
	Type  interface{} `json:"type"`
	Value string      `json:"value"`
}

type IdlV00Event struct {
	Fields []IdlV00EventField `json:"fields"`
	Name   string             `json:"name"`
}

type IdlV00EventField struct {
	Index bool        `json:"index"`
	Name  string      `json:"name"`
	Type  interface{} `json:"type"`
}

type IdlV00Instruction struct {
	Accounts                       []interface{}          `json:"accounts"`
	Args                           []IdlV00Field          `json:"args"`
	Discriminant                   *IdlV00InstructionDiscriminant `json:"discriminant,omitempty"`
	Docs                           []string               `json:"docs,omitempty"`
	LegacyOptionalAccountsStrategy *bool                  `json:"legacyOptionalAccountsStrategy,omitempty"`
	Name                           string                 `json:"name"`
	Returns                        interface{}            `json:"returns,omitempty"`
}

type IdlV00InstructionDiscriminant struct {
	Type  interface{} `json:"type"`
	Value int         `json:"value"`
}

type IdlV00AccountItem interface{}

type IdlV00Account struct {
	Desc              *string  `json:"desc,omitempty"`
	Docs              []string `json:"docs,omitempty"`
	IsMut             bool     `json:"isMut"`
	IsOptional        *bool    `json:"isOptional,omitempty"`
	IsOptionalSigner  *bool    `json:"isOptionalSigner,omitempty"`
	IsSigner          bool     `json:"isSigner"`
	Name              string   `json:"name"`
	Optional          *bool    `json:"optional,omitempty"`
	Pda               *IdlV00Pda `json:"pda,omitempty"`
	Relations         []string `json:"relations,omitempty"`
}

type IdlV00Pda struct {
	ProgramId *interface{}   `json:"programId,omitempty"`
	Seeds     []interface{} `json:"seeds"`
}

type IdlV00Seed interface{}

type IdlV00SeedConst struct {
	Kind  string      `json:"kind"`
	Type  interface{} `json:"type"`
	Value interface{} `json:"value"`
}

type IdlV00SeedArg struct {
	Kind string      `json:"kind"`
	Path string      `json:"path"`
	Type interface{} `json:"type"`
}

type IdlV00SeedAccount struct {
	Account *string     `json:"account,omitempty"`
	Kind    string      `json:"kind"`
	Path    string      `json:"path"`
	Type    interface{} `json:"type"`
}

type IdlV00Accounts struct {
	Accounts []IdlV00AccountItem `json:"accounts"`
	Docs     []string            `json:"docs,omitempty"`
	Name     string              `json:"name"`
}

type IdlV00Field struct {
	Docs *[]string   `json:"docs,omitempty"`
	Name string      `json:"name"`
	Type interface{} `json:"type"`
}

type IdlV00TypeDef struct {
	Docs *[]string        `json:"docs,omitempty"`
	Name string           `json:"name"`
	Type IdlV00TypeDefTy  `json:"type"`
}

type IdlV00AccountDef struct {
	Docs  *[]string              `json:"docs,omitempty"`
	Name  string                 `json:"name"`
	Seeds *[]interface{}         `json:"seeds,omitempty"`
	Size  *int                   `json:"size,omitempty"`
	Type  IdlV00TypeDefTyStruct  `json:"type"`
}

type IdlV00PdaDef struct {
	Docs  *[]string     `json:"docs,omitempty"`
	Name  string        `json:"name"`
	Seeds *[]interface{} `json:"seeds,omitempty"`
}

type IdlV00PdaSeedDef interface{}

type IdlV00TypeDefTyStruct struct {
	Fields []IdlV00Field `json:"fields"`
	Kind   string        `json:"kind"`
}

type IdlV00TypeDefTyEnum struct {
	Kind     string               `json:"kind"`
	Size     *interface{}         `json:"size,omitempty"`
	Variants []IdlV00EnumVariant  `json:"variants"`
}

type IdlV00TypeDefTyAlias struct {
	Kind  string      `json:"kind"`
	Value interface{} `json:"value"`
}

type IdlV00TypeDefTy interface{}

type IdlV00Type interface{}

type IdlV00TypeUnsignedInteger string
type IdlV00TypeSignedInteger string
type IdlV00TypeInteger interface{}
type IdlV00TypeDecimals string
type IdlV00TypeNumber interface{}

type IdlV00TypeDefined struct {
	Defined string `json:"defined"`
}

type IdlV00TypeOption struct {
	Fixed  *bool       `json:"fixed,omitempty"`
	Prefix *string     `json:"prefix,omitempty"`
	Option *interface{} `json:"option,omitempty"`
	COption *interface{} `json:"coption,omitempty"`
}

type IdlV00TypeVec struct {
	Size *interface{} `json:"size,omitempty"`
	Vec  interface{}  `json:"vec"`
}

type IdlV00TypeTuple struct {
	Tuple []interface{} `json:"tuple"`
}

type IdlV00TypeArray struct {
	Array [2]interface{} `json:"array"`
}

type IdlV00TypeHashMap struct {
	HashMap [2]interface{} `json:"hashMap"`
}

type IdlV00TypeBTreeMap struct {
	BTreeMap [2]interface{} `json:"bTreeMap"`
}

type IdlV00TypeMap struct {
	Size *interface{} `json:"size,omitempty"`
	// One of HashMap or BTreeMap
	HashMap  *[2]interface{} `json:"hashMap,omitempty"`
	BTreeMap *[2]interface{} `json:"bTreeMap,omitempty"`
}

type IdlV00TypeHashSet struct {
	HashSet interface{} `json:"hashSet"`
}

type IdlV00TypeBTreeSet struct {
	BTreeSet interface{} `json:"bTreeSet"`
}

type IdlV00TypeSet struct {
	Size *interface{} `json:"size,omitempty"`
	// One of HashSet or BTreeSet
	HashSet  *interface{} `json:"hashSet,omitempty"`
	BTreeSet *interface{} `json:"bTreeSet,omitempty"`
}

type IdlV00EnumVariant struct {
	Fields interface{} `json:"fields,omitempty"` // Either []IdlV00Field or []interface{}
	Name   string      `json:"name"`
}

type IdlV00EnumFields interface{}

type IdlV00EnumFieldsNamed []IdlV00Field

type IdlV00EnumFieldsTuple []interface{}

type IdlV00ErrorCode struct {
	Code int     `json:"code"`
	Docs *[]string `json:"docs,omitempty"`
	Msg  *string   `json:"msg,omitempty"`
	Name string    `json:"name"`
}