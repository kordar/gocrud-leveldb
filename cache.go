package gocrud_leveldb

import (
	"reflect"
	"strings"

	"github.com/spf13/cast"
)

var (
	fieldCacheData = map[string]map[string]fieldCache{}
)

type fieldCache struct {
	Key       string
	FieldName string
	FieldType interface{}
	Index     int
}

func GetCache(table string, obj interface{}) map[string]fieldCache {
	m := fieldCacheData[table]
	if m != nil {
		return m
	}

	m = map[string]fieldCache{}
	t := reflect.TypeOf(obj)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			name := field.Name
			jsonTag := field.Tag.Get("json")
			m[jsonTag] = fieldCache{
				Key:       jsonTag,
				FieldName: name,
				FieldType: field.Type.Name(),
				Index:     i,
			}
		}
		fieldCacheData[table] = m
		return m
	default:
		return nil
	}
}

func GetCacheFieldId(table string, v interface{}, ids []string) string {
	cache := GetCache(table, v)
	names := make([]string, 0)
	if cache == nil {
		m := cast.ToStringMapString(v)
		for _, id := range ids {
			if c, ok := m[id]; ok {
				names = append(names, c)
			}
		}
	} else {
		value := reflect.ValueOf(v)
		if value.Kind() == reflect.Ptr {
			value = value.Elem()
		}
		for _, id := range ids {
			if c, ok := cache[id]; ok {
				field := value.Field(c.Index)
				names = append(names, cast.ToString(field.Interface()))
			}
		}
	}

	return strings.Join(names, "-")
}
