package cache

import (
	"bytes"
	"sort"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// changedPaths 返回两个 protobuf 对象间可见业务字段的稳定路径
func changedPaths(before, after proto.Message) []string {
	if before == nil || after == nil {
		return nil
	}
	paths := make([]string, 0)
	collectChangedPaths(before.ProtoReflect(), after.ProtoReflect(), "", &paths)
	sort.Strings(paths)
	return paths
}

// collectChangedPaths 递归比较 protobuf 字段，不将未知字段纳入业务路径
func collectChangedPaths(before, after protoreflect.Message, prefix string, paths *[]string) {
	fields := before.Descriptor().Fields()
	for index := 0; index < fields.Len(); index++ {
		field := fields.Get(index)
		beforeHas := before.Has(field)
		afterHas := after.Has(field)
		fieldPath := string(field.Name())
		if prefix != "" {
			fieldPath = prefix + "." + fieldPath
		}
		if !beforeHas && !afterHas || beforeHas && afterHas && equalField(before.Get(field), after.Get(field), field) {
			continue
		}
		if field.IsList() || field.IsMap() || field.Kind() != protoreflect.MessageKind && field.Kind() != protoreflect.GroupKind {
			*paths = append(*paths, fieldPath)
			continue
		}
		if !beforeHas || !afterHas {
			*paths = append(*paths, fieldPath)
			continue
		}
		collectChangedPaths(before.Get(field).Message(), after.Get(field).Message(), fieldPath, paths)
	}
}

// equalField 比较单个 protobuf 字段的业务值
func equalField(before, after protoreflect.Value, field protoreflect.FieldDescriptor) bool {
	if field.IsList() {
		beforeList := before.List()
		afterList := after.List()
		if beforeList.Len() != afterList.Len() {
			return false
		}
		for index := 0; index < beforeList.Len(); index++ {
			if !equalValue(beforeList.Get(index), afterList.Get(index), field) {
				return false
			}
		}
		return true
	}
	if field.IsMap() {
		beforeMap := before.Map()
		afterMap := after.Map()
		if beforeMap.Len() != afterMap.Len() {
			return false
		}
		equal := true
		beforeMap.Range(func(key protoreflect.MapKey, value protoreflect.Value) bool {
			afterValue := afterMap.Get(key)
			if !afterMap.Has(key) || !equalValue(value, afterValue, field.MapValue()) {
				equal = false
				return false
			}
			return true
		})
		return equal
	}
	return equalValue(before, after, field)
}

// equalValue 比较 protobuf 标量或嵌套消息值
func equalValue(before, after protoreflect.Value, field protoreflect.FieldDescriptor) bool {
	switch field.Kind() {
	case protoreflect.BoolKind:
		return before.Bool() == after.Bool()
	case protoreflect.EnumKind:
		return before.Enum() == after.Enum()
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return before.Int() == after.Int()
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return before.Int() == after.Int()
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return before.Uint() == after.Uint()
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return before.Uint() == after.Uint()
	case protoreflect.FloatKind:
		return before.Float() == after.Float()
	case protoreflect.DoubleKind:
		return before.Float() == after.Float()
	case protoreflect.StringKind:
		return before.String() == after.String()
	case protoreflect.BytesKind:
		return bytes.Equal(before.Bytes(), after.Bytes())
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return proto.Equal(before.Message().Interface(), after.Message().Interface())
	default:
		return false
	}
}
