package orm

import "github.com/fatih/structs"

type IterationTypes string

const (
	ITERATION_TYPE_LIST     IterationTypes = "array_list"
	ITERATION_TYPE_HASH_MAP IterationTypes = "hash_map"
)

type MapperOption struct {
	autobinding       bool
	pkFields          []MapperOptionPkField
	copyIntoIteration bool
	iterTypes         IterationTypes
	pkIterMapKeys     []string
}

type MapperOptionPkField struct {
	model     interface{}
	fieldName []string
	faith     *structs.Struct
}

func NewMapperOption() MapperOption {
	return MapperOption{
		autobinding:   true,
		pkFields:      make([]MapperOptionPkField, 0),
		pkIterMapKeys: make([]string, 0),
	}
}

func NewMapperOptionPKField(model interface{}, fieldname []string) MapperOptionPkField {
	return MapperOptionPkField{
		model:     model,
		fieldName: fieldname,
		faith:     structs.New(model),
	}
}

func (m MapperOption) SetDisableBinding() MapperOption {
	m.autobinding = false
	return m
}

func (m MapperOption) SetOverridePKField(fields ...MapperOptionPkField) MapperOption {
	m.pkFields = fields
	return m
}

// Copy rows.Next() -> ArrayList
func (m MapperOption) SetIterationList() MapperOption {
	m.copyIntoIteration = true
	m.iterTypes = ITERATION_TYPE_LIST
	return m
}

// Copy rows.Next() with PK Field -> Map[pkVal]rowValues...
func (m MapperOption) SetIterationHashMap(rowColumnsName []string) MapperOption {
	m.copyIntoIteration = true
	m.iterTypes = ITERATION_TYPE_HASH_MAP
	m.pkIterMapKeys = rowColumnsName
	return m
}
