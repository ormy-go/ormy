# Contributing to ormy

Thanks for helping. Issues labeled [good first issue](https://github.com/ormy-go/ormy/labels/good%20first%20issue) are small and well described, so they are a good place to start. Security problems go through [SECURITY.md](SECURITY.md), not public issues.

## Issues first

Every change starts with an issue. Pick the template that fits: bug report, feature request or task. A bug report needs the smallest code that shows the problem; a failing test is ideal. If the bug also exists in gorm, say so and link the gorm issue or pull request.

For a small fix you can open the pull request right away, but link or open the issue it fixes.

## Running the tests

ormy needs Go 1.25 or newer. The unit tests need nothing else:

```sh
go test ./...
```

The integration tests in `tests/` are a separate Go module that builds against the four drivers checked out next to ormy. Clone them once from the ormy folder:

```sh
./.github/clone-drivers.sh
```

Then run the suite on sqlite, which needs no server:

```sh
cd tests
GOFLAGS=-mod=mod GORM_DIALECT=sqlite go test -count=1 ./...
```

For the other databases, start them with Docker and pick one with `GORM_DIALECT`. The default connection settings in `tests/tests_test.go` match `tests/compose.yml`.

```sh
cd tests
MSSQL_IMAGE=mcr.microsoft.com/mssql/server docker compose up -d --wait mysql postgres mssql
GOFLAGS=-mod=mod GORM_DIALECT=postgres go test -p 1 -count=1 ./...
```

Use `mysql`, `postgres` or `sqlserver` as the dialect. The SQL Server image is built for amd64 only, so on Apple Silicon turn on Rosetta in Docker Desktop. CI runs every pull request on all four databases.

Lint runs with golangci-lint and reports only problems on the lines you changed:

```sh
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --new-from-rev=origin/main ./...
```

## Pull requests

- Work on a branch and keep one change per pull request.
- A bug fix comes with a test that fails without the fix.
- Fill in the pull request template: what changed, why, and how you tested it.
- Keep gorm compatibility in mind. Code written for gorm should keep working; say in the template if your change breaks that.
- If behavior changes, add an entry under **Unreleased** in [MIGRATING.md](MIGRATING.md). Describe the old and new behavior, what users should change, and link the pull request.
- If you port a fix from a gorm pull request, link it and name its author in the description.
- The drivers require a tagged ormy release. A driver change that needs a new ormy API lands after that API is merged and tagged here.

A maintainer reviews the pull request and merges it once every check is green.
