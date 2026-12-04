module github.com/ormy-go/ormy/tests

go 1.25.0

require (
	github.com/google/uuid v1.6.0
	github.com/jinzhu/now v1.1.5
	github.com/lib/pq v1.12.3
	github.com/ormy-go/mysql v0.1.0
	github.com/ormy-go/ormy v0.1.0
	github.com/ormy-go/postgres v0.1.0
	github.com/ormy-go/sqlite v0.1.0
	github.com/ormy-go/sqlserver v0.1.0
	github.com/stretchr/testify v1.12.1
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/golang-sql/civil v0.0.0-20220223132316-b832511892a9 // indirect
	github.com/golang-sql/sqlexp v0.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.13.0 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/mattn/go-sqlite3 v1.14.53 // indirect
	github.com/microsoft/go-mssqldb v1.12.0 // indirect
	github.com/shopspring/decimal v1.4.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.55.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/ormy-go/ormy => ../

replace github.com/ormy-go/mysql => ../../mysql

replace github.com/ormy-go/postgres => ../../postgres

replace github.com/ormy-go/sqlite => ../../sqlite

replace github.com/ormy-go/sqlserver => ../../sqlserver
