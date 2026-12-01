package tests_test

import (
	"fmt"
	"testing"
)

// An auto-increment above MaxInt64 in a BIGINT UNSIGNED column comes back from LastInsertId as a
// negative int64. The IDs must still reach structs and maps.
func TestUnsignedIDAboveMaxInt64(t *testing.T) {
	if DB.Dialector.Name() != "mysql" {
		t.Skip("needs a BIGINT UNSIGNED auto-increment filled from LastInsertId")
	}

	type UnsignedIDRecord struct {
		ID   uint64
		Name string
	}
	DB.Migrator().DropTable(&UnsignedIDRecord{})
	if err := DB.AutoMigrate(&UnsignedIDRecord{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}
	if err := DB.Exec("ALTER TABLE unsigned_id_records AUTO_INCREMENT = 9223372036854775808").Error; err != nil {
		t.Fatalf("failed to move the auto-increment above MaxInt64, got error %v", err)
	}

	storedID := func(name string) uint64 {
		var record UnsignedIDRecord
		if err := DB.Where("name = ?", name).First(&record).Error; err != nil {
			t.Fatalf("failed to find %s, got error %v", name, err)
		}
		return record.ID
	}

	one := UnsignedIDRecord{Name: "one"}
	if err := DB.Create(&one).Error; err != nil {
		t.Fatalf("create failed, got error %v", err)
	}
	if want := storedID("one"); one.ID != want || want < 1<<63 {
		t.Errorf("struct: id %d, stored id %d", one.ID, want)
	}

	batch := []UnsignedIDRecord{{Name: "b1"}, {Name: "b2"}, {Name: "b3"}}
	if err := DB.CreateInBatches(&batch, 2).Error; err != nil {
		t.Fatalf("create in batches failed, got error %v", err)
	}
	for _, record := range batch {
		if want := storedID(record.Name); record.ID != want {
			t.Errorf("batch %s: id %d, stored id %d", record.Name, record.ID, want)
		}
	}

	maps := []map[string]interface{}{{"name": "m1"}, {"name": "m2"}}
	if err := DB.Model(&UnsignedIDRecord{}).Create(&maps).Error; err != nil {
		t.Fatalf("create from maps failed, got error %v", err)
	}
	for _, values := range maps {
		name := values["name"].(string)
		if got, want := fmt.Sprint(values["id"]), fmt.Sprint(storedID(name)); got != want {
			t.Errorf("map %s: id %s, stored id %s", name, got, want)
		}
	}
}

// A batch whose IDs cross MaxInt64 partway: the first ID is still a positive int64.
func TestUnsignedIDCrossesMaxInt64InBatch(t *testing.T) {
	if DB.Dialector.Name() != "mysql" {
		t.Skip("needs a BIGINT UNSIGNED auto-increment filled from LastInsertId")
	}

	type UnsignedBoundaryRecord struct {
		ID   uint64
		Name string
	}
	DB.Migrator().DropTable(&UnsignedBoundaryRecord{})
	if err := DB.AutoMigrate(&UnsignedBoundaryRecord{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}
	if err := DB.Exec("ALTER TABLE unsigned_boundary_records AUTO_INCREMENT = 9223372036854775807").Error; err != nil {
		t.Fatalf("failed to move the auto-increment to MaxInt64, got error %v", err)
	}

	maps := []map[string]interface{}{{"name": "below"}, {"name": "above"}}
	if err := DB.Model(&UnsignedBoundaryRecord{}).Create(&maps).Error; err != nil {
		t.Fatalf("create from maps failed, got error %v", err)
	}
	for _, values := range maps {
		var record UnsignedBoundaryRecord
		if err := DB.Where("name = ?", values["name"]).First(&record).Error; err != nil {
			t.Fatalf("failed to find %v, got error %v", values["name"], err)
		}
		if got, want := fmt.Sprint(values["id"]), fmt.Sprint(record.ID); got != want {
			t.Errorf("map %v: id %s, stored id %s", values["name"], got, want)
		}
	}
}
