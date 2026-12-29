package tests_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ormy-go/ormy"
	. "github.com/ormy-go/ormy/utils/tests"
)

func BenchmarkCreate(b *testing.B) {
	user := *GetUser("bench", Config{})

	for x := 0; x < b.N; x++ {
		user.ID = 0
		DB.Create(&user)
	}
}

func BenchmarkFind(b *testing.B) {
	user := *GetUser("find", Config{})
	DB.Create(&user)

	for x := 0; x < b.N; x++ {
		DB.Find(&User{}, "id = ?", user.ID)
	}
}

func BenchmarkScan(b *testing.B) {
	user := *GetUser("scan", Config{})
	DB.Create(&user)

	var u User
	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		DB.Raw("select * from users where id = ?", user.ID).Scan(&u)
	}
}

func BenchmarkScanSlice(b *testing.B) {
	DB.Exec("delete from users")
	for i := 0; i < 10_000; i++ {
		user := *GetUser(fmt.Sprintf("scan-%d", i), Config{})
		DB.Create(&user)
	}

	var u []User
	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		DB.Raw("select * from users").Scan(&u)
	}
}

func BenchmarkScanSlicePointer(b *testing.B) {
	DB.Exec("delete from users")
	for i := 0; i < 10_000; i++ {
		user := *GetUser(fmt.Sprintf("scan-%d", i), Config{})
		DB.Create(&user)
	}

	var u []*User
	b.ResetTimer()
	for x := 0; x < b.N; x++ {
		DB.Raw("select * from users").Scan(&u)
	}
}

func BenchmarkUpdate(b *testing.B) {
	user := *GetUser("find", Config{})
	DB.Create(&user)

	for x := 0; x < b.N; x++ {
		DB.Model(&user).Updates(map[string]interface{}{"Age": x})
	}
}

func BenchmarkDelete(b *testing.B) {
	user := *GetUser("find", Config{})

	for x := 0; x < b.N; x++ {
		user.ID = 0
		DB.Create(&user)
		DB.Delete(&user)
	}
}

// benchCreateRow is a five-column model for BenchmarkCreateInBatchesDryRun.
type benchCreateRow struct {
	ID        uint
	Name      string
	Age       int
	Email     string
	CreatedAt time.Time
}

// BenchmarkCreateInBatchesDryRun measures building the INSERT for 100 rows,
// without the round trip to the database.
func BenchmarkCreateInBatchesDryRun(b *testing.B) {
	rows := make([]benchCreateRow, 100)
	for i := range rows {
		rows[i] = benchCreateRow{Name: fmt.Sprintf("user%d", i), Age: 20 + i, Email: fmt.Sprintf("user%d@example.com", i)}
	}
	db := DB.Session(&ormy.Session{DryRun: true})
	b.ReportAllocs()
	for b.Loop() {
		for i := range rows {
			rows[i].ID = 0
			rows[i].CreatedAt = time.Time{}
		}
		if err := db.Create(&rows).Error; err != nil {
			b.Fatal(err)
		}
	}
}
