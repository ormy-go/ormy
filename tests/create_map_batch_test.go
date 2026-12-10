package tests_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/clause"
)

func TestCreateInBatchesFromMap(t *testing.T) {
	type BatchMapUser struct {
		ID   uint
		Name string
		Age  int
	}
	if err := DB.Migrator().DropTable(&BatchMapUser{}); err != nil {
		t.Fatal(err)
	}
	if err := DB.AutoMigrate(&BatchMapUser{}); err != nil {
		t.Fatal(err)
	}

	for _, returning := range []string{"automatic", "all", "partial"} {
		if returning != "automatic" && DB.Dialector.Name() != "postgres" && DB.Dialector.Name() != "sqlite" {
			continue
		}
		for _, pointer := range []bool{false, true} {
			for _, configured := range []bool{false, true} {
				for _, size := range []struct{ count, batch int }{{1, 500}, {5, 2}} {
					t.Run(fmt.Sprintf("%s/pointer=%t/configured=%t/count=%d", returning, pointer, configured, size.count), func(t *testing.T) {
						// Keep spare capacity and a sentinel to detect writes beyond the input,
						// as well as corruption of subsequent batches sharing the same array.
						backing := make([]map[string]interface{}, size.count+1)
						backing[size.count] = map[string]interface{}{"sentinel": true}
						rows := backing[:size.count]
						for i := range rows {
							rows[i] = map[string]interface{}{"Name": fmt.Sprintf("%s_%d", t.Name(), i), "Age": 18 + i}
						}
						var value interface{} = rows
						if pointer {
							value = &rows
						}
						tx := DB.Model(&BatchMapUser{})
						if returning == "all" {
							tx = tx.Clauses(clause.Returning{})
						}
						if returning == "partial" {
							tx = tx.Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}, {Name: "age"}}})
						}
						var result *ormy.DB
						if configured {
							result = tx.Session(&ormy.Session{CreateBatchSize: size.batch}).Create(value)
						} else {
							result = tx.CreateInBatches(value, size.batch)
						}
						if result.Error != nil {
							t.Fatal(result.Error)
						}
						if result.RowsAffected != int64(size.count) || len(rows) != size.count {
							t.Fatalf("rows affected=%d, input length=%d, want %d", result.RowsAffected, len(rows), size.count)
						}
						if backing[size.count]["sentinel"] != true {
							t.Fatalf("overwrote spare capacity: %v", backing[size.count])
						}
						var stored []BatchMapUser
						if err := DB.Where("name LIKE ?", t.Name()+"_%").Order("id").Find(&stored).Error; err != nil {
							t.Fatal(err)
						}
						if len(stored) != size.count {
							t.Fatalf("stored %d rows, want %d: %+v", len(stored), size.count, stored)
						}
						for i, user := range stored {
							name := fmt.Sprintf("%s_%d", t.Name(), i)
							if user.Name != name || user.Age != 18+i || user.ID == 0 {
								t.Fatalf("row %d: %+v", i, user)
							}
							if fmt.Sprint(rows[i]["id"]) != fmt.Sprint(user.ID) {
								t.Fatalf("row %d: returned id=%v, stored id=%d", i, rows[i]["id"], user.ID)
							}
							nameKey, ageKey := "Name", "Age"
							if returning == "all" {
								nameKey, ageKey = "name", "age"
							}
							if rows[i][nameKey] != name || fmt.Sprint(rows[i][ageKey]) != fmt.Sprint(18+i) {
								t.Fatalf("row %d lost input fields: %v", i, rows[i])
							}
							if returning == "partial" && fmt.Sprint(rows[i]["age"]) != fmt.Sprint(user.Age) {
								t.Fatalf("row %d missing returned age: %v", i, rows[i])
							}
						}
					})
				}
			}
		}
	}
}

func TestCreateInBatchesFromMapRollback(t *testing.T) {
	type BatchMapUniqueUser struct {
		ID   uint
		Name string `gorm:"unique"`
	}
	for _, skip := range []bool{false, true} {
		for _, pointer := range []bool{false, true} {
			for _, configured := range []bool{false, true} {
				t.Run(fmt.Sprintf("skip=%t/pointer=%t/configured=%t", skip, pointer, configured), func(t *testing.T) {
					if err := DB.Migrator().DropTable(&BatchMapUniqueUser{}); err != nil {
						t.Fatal(err)
					}
					if err := DB.AutoMigrate(&BatchMapUniqueUser{}); err != nil {
						t.Fatal(err)
					}
					rows := []map[string]interface{}{{"Name": "alice"}, {"Name": "bob"}, {"Name": "alice"}}
					var value interface{} = rows
					if pointer {
						value = &rows
					}
					tx := DB.Session(&ormy.Session{SkipDefaultTransaction: skip}).Model(&BatchMapUniqueUser{})
					var result *ormy.DB
					if configured {
						result = tx.Session(&ormy.Session{CreateBatchSize: 2}).Create(value)
					} else {
						result = tx.CreateInBatches(value, 2)
					}
					if result.Error == nil {
						t.Fatal("expected unique constraint error in the second batch")
					}
					if result.RowsAffected != 2 {
						t.Fatalf("completed batch rows=%d, want 2", result.RowsAffected)
					}
					var count int64
					if err := DB.Model(&BatchMapUniqueUser{}).Count(&count).Error; err != nil {
						t.Fatal(err)
					}
					var want int64
					if skip {
						want = 2
					}
					if count != want {
						t.Fatalf("persisted %d rows, want %d", count, want)
					}
					if rows[2]["Name"] != "alice" {
						t.Fatalf("second batch corrupted: %v", rows[2])
					}
				})
			}
		}
	}
}

func TestScanMapSliceReplacesPreviousResults(t *testing.T) {
	type MapScanUser struct {
		ID   uint
		Name string
	}
	if err := DB.Migrator().DropTable(&MapScanUser{}); err != nil {
		t.Fatal(err)
	}
	if err := DB.AutoMigrate(&MapScanUser{}); err != nil {
		t.Fatal(err)
	}
	user := MapScanUser{Name: "alice"}
	if err := DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	rows := []map[string]interface{}{{"stale": true}}
	if err := DB.Model(&MapScanUser{}).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0]["name"] != "alice" || rows[0]["stale"] != nil {
		t.Fatalf("unexpected results: %v", rows)
	}
	if err := DB.Model(&MapScanUser{}).Where("1 = 0").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected empty results, got %v", rows)
	}
}

func TestCreateInBatchesFromMapOnConflictDoNothing(t *testing.T) {
	if DB.Name() == "sqlserver" {
		t.Skip("sqlserver inserts explicit IDs into an IDENTITY column through its own path")
	}
	type ConflictMapUser struct {
		ID   uint
		Name string
	}
	DB.Migrator().DropTable(&ConflictMapUser{})
	if err := DB.AutoMigrate(&ConflictMapUser{}); err != nil {
		t.Fatalf("failed to migrate, got error %v", err)
	}
	if err := DB.Create(&ConflictMapUser{ID: 1, Name: "existing"}).Error; err != nil {
		t.Fatalf("failed to create the existing row, got error %v", err)
	}

	// RETURNING leaves out the row that hits the conflict, so the returned row can't be
	// matched to its input map; the maps must not get another row's values.
	rows := []map[string]interface{}{{"id": 1, "name": "conflict"}, {"id": 5, "name": "new"}}
	err := DB.Model(&ConflictMapUser{}).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 10).Error
	if err != nil {
		t.Fatalf("create failed, got error %v", err)
	}
	if fmt.Sprint(rows[0]["id"]) != "1" || fmt.Sprint(rows[1]["id"]) != "5" || len(rows) != 2 {
		t.Errorf("input maps were changed by ON CONFLICT DO NOTHING: %v", rows)
	}

	var users []ConflictMapUser
	DB.Order("id").Find(&users)
	if len(users) != 2 || users[0].Name != "existing" || users[1].ID != 5 {
		t.Errorf("unexpected rows in the table: %v", users)
	}
}

// Without RETURNING the IDs come from LastInsertId plus an offset per row, and with RETURNING the
// database leaves the skipped row out. Either way nothing says which row was skipped, so a row may
// stay without its ID, but must never get the ID of another row.
func TestCreateInBatchesSkippedRowIDs(t *testing.T) {
	if DB.Name() == "sqlserver" {
		t.Skip("sqlserver can't skip a conflict on a non-primary unique key and returns an error")
	}
	skips := map[string]clause.Expression{"on conflict do nothing": clause.OnConflict{DoNothing: true}}
	if DB.Name() == "mysql" {
		skips["insert ignore"] = clause.Insert{Modifier: "IGNORE"}
	}

	for name, skip := range skips {
		t.Run(name, func(t *testing.T) {
			if err := errors.Join(DB.Migrator().DropTable(&SkippedRowUser{}), DB.AutoMigrate(&SkippedRowUser{})); err != nil {
				t.Fatalf("failed to recreate the table, got error %v", err)
			}
			if err := DB.Create(&SkippedRowUser{Name: "existing"}).Error; err != nil {
				t.Fatalf("failed to create the existing row, got error %v", err)
			}

			users := []SkippedRowUser{{Name: "existing"}, {Name: "new"}}
			rows := []map[string]interface{}{{"name": "existing"}, {"name": "newer"}}
			err := errors.Join(
				DB.Clauses(skip).Create(&users).Error,
				DB.Model(&SkippedRowUser{}).Clauses(skip).Create(&rows).Error,
			)
			if err != nil {
				t.Fatalf("create failed, got error %v", err)
			}
			for _, user := range users {
				checkOwnID(t, user.Name, user.ID)
			}
			for _, row := range rows {
				checkOwnID(t, fmt.Sprint(row["name"]), row["id"])
			}
		})
	}
}

type SkippedRowUser struct {
	ID   uint
	Name string `gorm:"size:64;uniqueIndex"`
}

// checkOwnID fails when a row got an ID that belongs to another row. A missing ID is fine.
func checkOwnID(t *testing.T, name string, id interface{}) {
	t.Helper()
	var stored SkippedRowUser
	if id != nil && fmt.Sprint(id) != "0" && (DB.First(&stored, id).Error != nil || stored.Name != name) {
		t.Errorf("%q got ID %v, which belongs to %q", name, id, stored.Name)
	}
}

// ON CONFLICT DO UPDATE (#93): mysql numbers only the inserted rows from LastInsertId, and counts an
// updated row as 2 affected rows, so a row that updated another one must not be numbered, nor shift
// the rows after it. A row may stay without its ID, but must never get the ID of another row.
func TestCreateInBatchesUpsertedRowIDs(t *testing.T) {
	if DB.Name() == "sqlserver" {
		t.Skip("sqlserver upserts with MERGE through its own path")
	}
	upserts := map[string]clause.OnConflict{
		"update all": {Columns: []clause.Column{{Name: "name"}}, UpdateAll: true},
		"do updates": {Columns: []clause.Column{{Name: "name"}}, DoUpdates: clause.AssignmentColumns([]string{"note"})},
	}

	for name, upsert := range upserts {
		t.Run(name, func(t *testing.T) {
			if err := errors.Join(DB.Migrator().DropTable(&UpsertedRowUser{}), DB.AutoMigrate(&UpsertedRowUser{})); err != nil {
				t.Fatalf("failed to recreate the table, got error %v", err)
			}
			if err := DB.Create(&[]UpsertedRowUser{{Name: "old", Note: "v1"}, {Name: "other"}}).Error; err != nil {
				t.Fatalf("failed to create the existing rows, got error %v", err)
			}

			users := []UpsertedRowUser{{Name: "old", Note: "v2"}, {Name: "new"}}
			rows := []map[string]interface{}{{"name": "old", "note": "v3"}, {"name": "newer", "note": ""}}
			err := errors.Join(
				DB.Clauses(upsert).Create(&users).Error,
				DB.Model(&UpsertedRowUser{}).Clauses(upsert).Create(&rows).Error,
			)
			if err != nil {
				t.Fatalf("upsert failed, got error %v", err)
			}
			for _, user := range users {
				checkOwnUpsertedID(t, user.Name, user.ID)
			}
			for _, row := range rows {
				checkOwnUpsertedID(t, fmt.Sprint(row["name"]), row["id"])
			}
			var old UpsertedRowUser
			if err := DB.First(&old, "name = ?", "old").Error; err != nil || old.Note != "v3" {
				t.Errorf("the row old wasn't updated: %+v, error %v", old, err)
			}

			// Rows that are all inserted still get their IDs.
			fresh := []UpsertedRowUser{{Name: "fresh1"}, {Name: "fresh2"}}
			if err := DB.Clauses(upsert).Create(&fresh).Error; err != nil {
				t.Fatalf("upsert failed, got error %v", err)
			}
			for _, user := range fresh {
				if user.ID == 0 {
					t.Errorf("%q got no ID", user.Name)
				}
				checkOwnUpsertedID(t, user.Name, user.ID)
			}
		})
	}
}

type UpsertedRowUser struct {
	ID   uint
	Name string `gorm:"size:64;uniqueIndex"`
	Note string
}

func checkOwnUpsertedID(t *testing.T, name string, id interface{}) {
	t.Helper()
	var stored UpsertedRowUser
	if id != nil && fmt.Sprint(id) != "0" && (DB.First(&stored, id).Error != nil || stored.Name != name) {
		t.Errorf("%q got ID %v, which belongs to %q", name, id, stored.Name)
	}
}
