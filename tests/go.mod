module github.com/ormy-go/ormy/tests

go 1.25.0

require (
	github.com/google/uuid v1.6.0
	github.com/jinzhu/now v1.1.5
	github.com/lib/pq v1.10.9
	github.com/ormy-go/mysql v0.0.0-00010101000000-000000000000
	github.com/ormy-go/ormy v0.0.0-00010101000000-000000000000
	github.com/ormy-go/postgres v0.0.0-00010101000000-000000000000
	github.com/ormy-go/sqlite v0.0.0-00010101000000-000000000000
	github.com/ormy-go/sqlserver v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.11.1
)

require (
	filippo.io/edwards25519 v1.1.1 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/go-sql-driver/mysql v1.9.3 // indirect
	github.com/golang-sql/civil v0.0.0-20220223132316-b832511892a9 // indirect
	github.com/golang-sql/sqlexp v0.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.10.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/mattn/go-sqlite3 v1.14.49 // indirect
	github.com/microsoft/go-mssqldb v1.9.6 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/shopspring/decimal v1.4.0 // indirect
	golang.org/x/crypto v0.52.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/text v0.37.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/ormy-go/ormy => ../

replace github.com/ormy-go/mysql => ../../mysql

replace github.com/ormy-go/postgres => ../../postgres

replace github.com/ormy-go/sqlite => ../../sqlite

replace github.com/ormy-go/sqlserver => ../../sqlserver
