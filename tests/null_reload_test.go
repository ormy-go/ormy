package tests_test

import (
	"database/sql"
	"testing"
	"time"

	. "github.com/ormy-go/ormy/utils/tests"
)

// Loading a row into a struct that already holds values must overwrite fields whose column is now
// NULL, the same as loading into a fresh struct.
func TestReloadNullIntoUsedStruct(t *testing.T) {
	type NullReload struct {
		ID      int
		TimePtr *time.Time
		Time    time.Time `gorm:"default:NULL"`
		IntPtr  *int64
		Int     int64 `gorm:"default:NULL"`
		UintPtr *uint64
		Uint    uint64 `gorm:"default:NULL"`
		StrPtr  *string
		Str     string `gorm:"default:NULL"`
		BoolPtr *bool
		Bool    bool `gorm:"default:NULL"`
		FltPtr  *float64
		Flt     float64 `gorm:"default:NULL"`
		NullStr sql.NullString
		NullPtr *sql.NullString
	}

	if err := DB.Migrator().DropTable(&NullReload{}); err != nil {
		t.Fatalf("failed to drop table, got error %v", err)
	}
	if err := DB.AutoMigrate(&NullReload{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}

	now := time.Now().Round(time.Second)
	i, u, s, b, f := int64(1), uint64(2), "s", true, 3.5
	row := NullReload{
		TimePtr: &now, Time: now, IntPtr: &i, Int: i, UintPtr: &u, Uint: u,
		StrPtr: &s, Str: s, BoolPtr: &b, Bool: b, FltPtr: &f, Flt: f,
		NullStr: sql.NullString{String: s, Valid: true}, NullPtr: &sql.NullString{String: s, Valid: true},
	}
	if err := DB.Create(&row).Error; err != nil {
		t.Fatalf("create failed, got error %v", err)
	}

	var reused NullReload
	if err := DB.First(&reused, row.ID).Error; err != nil {
		t.Fatalf("first load failed, got error %v", err)
	}

	columns := map[string]interface{}{}
	for _, name := range []string{"time_ptr", "time", "int_ptr", "int", "uint_ptr", "uint", "str_ptr", "str", "bool_ptr", "bool", "flt_ptr", "flt", "null_str", "null_ptr"} {
		columns[name] = nil
	}
	if err := DB.Model(&NullReload{}).Where("id = ?", row.ID).Updates(columns).Error; err != nil {
		t.Fatalf("failed to set the columns to NULL, got error %v", err)
	}

	var fresh NullReload
	if err := DB.First(&fresh, row.ID).Error; err != nil {
		t.Fatalf("fresh load failed, got error %v", err)
	}
	if err := DB.First(&reused, row.ID).Error; err != nil {
		t.Fatalf("reload failed, got error %v", err)
	}
	AssertEqual(t, reused, fresh)

	// Columns left out of the select keep their values.
	reused.TimePtr = &now
	if err := DB.Select("id").First(&reused, row.ID).Error; err != nil {
		t.Fatalf("reload of selected columns failed, got error %v", err)
	}
	AssertEqual(t, reused.TimePtr, &now)
}

// With SELECT * over a LEFT JOIN, a column of the joined table can share its name, and so its field,
// with a column of the main table. A NULL there, from a row with no match, keeps the first value.
func TestRepeatedNullColumnKeepsValue(t *testing.T) {
	user := *GetUser("repeated_null_column", Config{})
	if err := DB.Create(&user).Error; err != nil {
		t.Fatalf("create failed, got error %v", err)
	}

	var users []User
	if err := DB.Raw("SELECT users.id, users.name, pets.id, pets.name FROM users LEFT JOIN pets ON pets.user_id = users.id WHERE users.id = ?", user.ID).Scan(&users).Error; err != nil {
		t.Fatalf("scan failed, got error %v", err)
	}
	if len(users) != 1 || users[0].ID != user.ID || users[0].Name != user.Name {
		t.Errorf("got %+v, want id %d and name %q", users, user.ID, user.Name)
	}
}
