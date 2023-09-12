package orm

import (
	"reflect"
	"strings"
	"sync"

	"github.com/fatih/structs"
)

type modelStruct struct {
	fieldname        string        // fieldname ใช้สำหรับ reference ของ pk
	name             string        // ชื่อ Type model
	model            interface{}   // ค่าของ model เช่น new(models.User)
	modelType        reflect.Type  // reflect.TypeOf(new(models.User))
	modelSlice       reflect.Value // value reflect.Value( []*models.User)
	pkM              *sync.Map     // map สำหรับทำ duplicate PK
	pkFields         []string
	refFields        []string // binding modelRef -> main
	isReferenceModel bool
}

type modelStructs []modelStruct

func newMainModelStruct(model interface{}) modelStruct {
	var modelType = reflect.TypeOf(model)
	var ptrs = getEmptySlice(modelType)
	ms := modelStruct{
		name:             modelType.String(),
		model:            model,
		modelType:        modelType,
		modelSlice:       ptrs,
		pkM:              new(sync.Map),
		isReferenceModel: false,
	}
	if ms.IsMainModel() {
		faith := structs.New(model)
		pkFields, fkFields := getFieldMetaData(faith)

		ms.pkFields = pkFields
		ms.refFields = fkFields
	}

	return ms
}
func newRefModelStruct(model interface{}, fieldName string, refFields []string) modelStruct {
	var modelType = reflect.TypeOf(model)
	var ptrs = getEmptySlice(modelType)
	ms := modelStruct{
		fieldname:        fieldName,
		name:             modelType.String(),
		model:            model,
		modelType:        modelType,
		modelSlice:       ptrs,
		pkM:              new(sync.Map),
		isReferenceModel: true,
		refFields:        refFields,
	}

	return ms
}

func (m modelStruct) IsZero() bool {
	return m.name == ""
}

func (m modelStruct) IsMainModel() bool {
	return !m.isReferenceModel
}

func (m modelStructs) GetMainModel() modelStruct {
	for index := range m {
		if m[index].IsMainModel() {
			return m[index]
		}
	}
	return modelStruct{}
}

func (m modelStructs) GetRefModelByFieldName(fieldName string) modelStruct {
	if len(m) > 0 {
		for index := range m {
			if strings.EqualFold(m[index].fieldname, fieldName) {
				return m[index]
			}
		}
	}
	return modelStruct{}
}
