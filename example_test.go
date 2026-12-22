package ormy_test

import (
	"context"
	"fmt"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/utils/tests"
)

// The examples in this file use the dummy dialector from utils/tests and
// DryRun sessions so that they run without a database server and print the
// SQL ormy builds. In a real program, open the database with a driver
// instead, for example:
//
//	db, err := ormy.Open(postgres.Open(dsn), &ormy.Config{})
//
// and drop the Session(&ormy.Session{DryRun: true}) calls.

type exampleUser struct {
	ormy.Model
	Name  string
	Age   uint
	Posts []examplePost
}

type examplePost struct {
	ormy.Model
	Title         string
	ExampleUserID uint
}

func exampleDB() *ormy.DB {
	db, err := ormy.Open(tests.DummyDialector{}, &ormy.Config{})
	if err != nil {
		panic(err)
	}
	return db
}

func ExampleOpen() {
	db, err := ormy.Open(tests.DummyDialector{}, &ormy.Config{})
	if err != nil {
		panic(err)
	}
	fmt.Println(db.Dialector.Name())
	// Output: dummy
}

func ExampleDB_Create() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	user := exampleUser{Name: "Ada", Age: 36}
	result := db.Create(&user)
	fmt.Println(result.Statement.SQL.String())
	// Output:
	// INSERT INTO `example_users` (`created_at`,`updated_at`,`deleted_at`,`name`,`age`) VALUES (?,?,?,?,?) RETURNING `id`
}

func ExampleDB_First() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	var user exampleUser
	result := db.First(&user, 1)
	fmt.Println(result.Statement.SQL.String())
	fmt.Println(result.Statement.Vars)
	// Output:
	// SELECT * FROM `example_users` WHERE `example_users`.`id` = ? AND `example_users`.`deleted_at` IS NULL ORDER BY `example_users`.`id` LIMIT ?
	// [1 1]
}

func ExampleDB_Find() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	var users []exampleUser
	result := db.Where("age >= ?", 18).Find(&users)
	fmt.Println(result.Statement.SQL.String())
	fmt.Println(result.Statement.Vars)
	// Output:
	// SELECT * FROM `example_users` WHERE age >= ? AND `example_users`.`deleted_at` IS NULL
	// [18]
}

func ExampleDB_Updates() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	result := db.Model(&exampleUser{}).Where("name = ?", "Ada").
		Updates(map[string]interface{}{"age": 37})
	fmt.Println(result.Statement.SQL.String())
	// Output:
	// UPDATE `example_users` SET `age`=?,`updated_at`=? WHERE name = ? AND `example_users`.`deleted_at` IS NULL
}

func ExampleDB_Preload() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	var users []exampleUser
	result := db.Preload("Posts").Find(&users)
	fmt.Println(result.Statement.SQL.String())
	// Output:
	// SELECT * FROM `example_users` WHERE `example_users`.`deleted_at` IS NULL
}

func ExampleDB_Transaction() {
	db := exampleDB()

	// Returning an error from the function rolls the transaction back;
	// returning nil commits it. This example only compiles: it needs a
	// real database connection to run.
	_ = db.Transaction(func(tx *ormy.DB) error {
		if err := tx.Create(&exampleUser{Name: "Ada"}).Error; err != nil {
			return err
		}
		return tx.Model(&exampleUser{}).Where("name = ?", "Ada").
			Update("age", 37).Error
	})
}

func ExampleG() {
	db := exampleDB().Session(&ormy.Session{DryRun: true})

	// The generics API is typed by the model: no destination value to pass.
	users, err := ormy.G[exampleUser](db).Where("age >= ?", 18).Find(context.Background())
	fmt.Println(len(users), err)
	// Output: 0 <nil>
}
