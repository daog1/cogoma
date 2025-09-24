package typeNodes

import (
	"fmt"
	"reflect"
	"unsafe"
)

func SetPrivateField(obj interface{}, fieldName string, newValue interface{}) error {
	// 获取反射值
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("obj must be a non-nil pointer")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("obj must point to a struct")
	}

	// 获取字段
	field := v.FieldByName(fieldName)
	if !field.IsValid() {
		return fmt.Errorf("field %s not found", fieldName)
	}

	// 获取 newValue 的反射值
	newVal := reflect.ValueOf(newValue)
	if !newVal.Type().AssignableTo(field.Type()) {
		return fmt.Errorf("newValue type %s is not assignable to field type %s", newVal.Type(), field.Type())
	}
	// 如果字段不可设置，使用 unsafe 修改
	if !field.CanSet() {
		ptr := unsafe.Pointer(field.UnsafeAddr())
		switch field.Kind() {
		case reflect.String:
			*(*string)(ptr) = newVal.String()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			*(*int64)(ptr) = newVal.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			*(*uint64)(ptr) = newVal.Uint()
		case reflect.Float32, reflect.Float64:
			*(*float64)(ptr) = newVal.Float()
		case reflect.Bool:
			*(*bool)(ptr) = newVal.Bool()
		default:
			return fmt.Errorf("unsupported field type: %s", field.Type())
		}
	} else {
		// 如果字段可设置，直接使用反射
		field.Set(newVal)
	}
	return nil
}
