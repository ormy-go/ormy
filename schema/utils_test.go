package schema

import (
	"context"
	"reflect"
	"sync"
	"testing"
)

func TestRemoveSettingFromTag(t *testing.T) {
	tags := map[string]string{
		`gorm:"before:value;column:db;after:value" other:"before:value;column:db;after:value"`:  `gorm:"before:value;after:value" other:"before:value;column:db;after:value"`,
		`gorm:"before:value;column:db;" other:"before:value;column:db;after:value"`:             `gorm:"before:value;" other:"before:value;column:db;after:value"`,
		`gorm:"before:value;column:db" other:"before:value;column:db;after:value"`:              `gorm:"before:value;" other:"before:value;column:db;after:value"`,
		`gorm:"column:db" other:"before:value;column:db;after:value"`:                           `gorm:"" other:"before:value;column:db;after:value"`,
		`gorm:"before:value;column:db ;after:value" other:"before:value;column:db;after:value"`: `gorm:"before:value;after:value" other:"before:value;column:db;after:value"`,
		`gorm:"before:value;column:db; after:value" other:"before:value;column:db;after:value"`: `gorm:"before:value; after:value" other:"before:value;column:db;after:value"`,
		`gorm:"before:value;column; after:value" other:"before:value;column:db;after:value"`:    `gorm:"before:value; after:value" other:"before:value;column:db;after:value"`,
	}

	for k, v := range tags {
		if string(removeSettingFromTag(reflect.StructTag(k), "column")) != v {
			t.Errorf("%v after removeSettingFromTag should equal %v, but got %v", k, v, removeSettingFromTag(reflect.StructTag(k), "column"))
		}
	}
}

func TestParseTagSettingWithDoubleQuoteEscape(t *testing.T) {
	tag := `gorm:"expression:to_tsvector('english', \"Name\")"`
	settings := ParseTagSetting(reflect.StructTag(tag).Get("gorm"), ";")
	if v, ok := settings["EXPRESSION"]; !ok || v != `to_tsvector('english', "Name")` {
		t.Errorf("ParseTagSetting did not handle escaped double quotes correctly: got %#v", v)
	}
}

func TestGetIdentityFieldValuesMapFromMap(t *testing.T) {
	type Record struct {
		ID     uint   `gorm:"primaryKey"`
		Locale string `gorm:"primaryKey;column:lang"`
	}

	record, err := Parse(&Record{}, &sync.Map{}, NamingStrategy{})
	if err != nil {
		t.Fatalf("failed to parse schema: %v", err)
	}
	id, locale := record.LookUpField("ID"), record.LookUpField("Locale")

	tests := []struct {
		name   string
		value  interface{}
		fields []*Field
		want   [][]interface{}
	}{
		{"column names", map[string]interface{}{"id": uint(1), "lang": "en"}, []*Field{id, locale}, [][]interface{}{{uint(1), "en"}}},
		{"field names", map[string]interface{}{"ID": uint(1), "Locale": "en"}, []*Field{id, locale}, [][]interface{}{{uint(1), "en"}}},
		{"pointer", &map[string]interface{}{"ID": uint(1)}, []*Field{id}, [][]interface{}{{uint(1)}}},
		{"zero value under the column name", map[string]uint{"id": 0}, []*Field{id}, [][]interface{}{{uint(0)}}},
		{"one of two keys", map[string]interface{}{"ID": uint(1)}, []*Field{id, locale}, [][]interface{}{{uint(1), ""}}},
		{"no key", map[string]interface{}{"name": "x"}, []*Field{id, locale}, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			groups, got := GetIdentityFieldValuesMap(context.Background(), reflect.ValueOf(test.value), test.fields)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("expected values %#v, got %#v", test.want, got)
			}
			if len(groups) != len(test.want) {
				t.Errorf("expected %d groups, got %d", len(test.want), len(groups))
			}
		})
	}
}
