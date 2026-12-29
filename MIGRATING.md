# Moving from gorm to ormy

Start with the [import changes](README.md#moving-from-gorm). Keep your `gorm` struct tags.
Then check the sections for the version you plan to use and every earlier version.
If you already use ormy, read only the sections newer than your current version.

- [v0.1.0](#v010) covers the initial fork, including transaction cleanup, returned IDs and migrations.
- [v0.2.0](#v020) changes which rows and associations a write can affect.
- [Unreleased](#unreleased) applies only to builds from the main branch.

## v0.1.0

Use Go 1.25 or later and the [ormy drivers](README.md#status). The initial release supports
PostgreSQL, MySQL, SQLite and SQL Server. Projects using GaussDB need a compatible
driver before switching. See [#16](https://github.com/ormy-go/ormy/pull/16), [#21](https://github.com/ormy-go/ormy/pull/21) and the [release notes](https://github.com/ormy-go/ormy/releases/tag/v0.1.0).

### Connections and errors

| What changed | What to check in your code |
| --- | --- |
| A panic in a write callback rolls back the default transaction. [#42](https://github.com/ormy-go/ormy/pull/42) | The panic still propagates. If you recover, start a fresh transaction before retrying. |
| With `PrepareStmt`, expired statements close and ormy prepares an evicted statement again when needed. [#44](https://github.com/ormy-go/ormy/pull/44) | Remove retries that only handled a cached statement closing during eviction. Keep handling database errors. |
| A panic in a custom `Scan` method no longer leaves the rows locked. [#45](https://github.com/ormy-go/ormy/pull/45) | Return errors from scanners for invalid input. Continue to close rows you obtain with `Rows()`. |
| The contexts created for `DefaultTransactionTimeout` and `DefaultContextTimeout` are cancelled when their work ends. [#46](https://github.com/ormy-go/ormy/pull/46) | Give work that outlives a callback its own context. For `Row` and `Rows`, read the result before the deadline. |
| A cancelled write preserves `context.Canceled` even if rollback finds a closed transaction. [#47](https://github.com/ormy-go/ormy/pull/47) | Check `errors.Is(err, context.Canceled)` before retrying. |
| If preparation fails with `PrepareStmt`, `Row()` retries the query without preparing it. [#48](https://github.com/ormy-go/ormy/pull/48) | Check the error from `row.Scan(...)` or `row.Err()`. |

### Reads and writes

| What changed | What to check in your code |
| --- | --- |
| Batch inserts can write generated IDs back into maps. Scanning into a reused slice of maps replaces the previous result. [#50](https://github.com/ormy-go/ormy/pull/50) | Read the updated maps. If you collect several result sets, append each to a separate slice yourself. |
| MySQL can return unsigned IDs above `math.MaxInt64`. [#53](https://github.com/ormy-go/ormy/pull/53) | Use `uint64` for large unsigned keys. A map value can be a `uint64` even if smaller IDs were `int64`. |
| A batch with `ON CONFLICT DO NOTHING` can skip inputs. ormy matches returned rows by key where possible and can leave IDs unset when the match is ambiguous. MySQL also checks the affected row count. [#68](https://github.com/ormy-go/ormy/pull/68) [#69](https://github.com/ormy-go/ormy/pull/69) | Include the primary key in explicit `RETURNING` lists. If you need every ID, query by a unique key after the insert. |
| Reloading a struct clears stale values for columns that became NULL. A repeated column name in a join keeps the earlier value if the later column is NULL. [#59](https://github.com/ormy-go/ormy/pull/59) | Use nullable fields to distinguish NULL from zero. Alias columns that share a name in a join. |
| On the update path, `FirstOrCreate` reads computed `Assign(map[string]any{"visits": ormy.Expr("visits + 1")})` values back into the destination. [#58](https://github.com/ormy-go/ormy/pull/58) [#61](https://github.com/ormy-go/ormy/pull/61) | Remove any second application of the same calculation. Without `RETURNING`, the read can be a separate query. Use a transaction if a concurrent change would matter. |
| Updates through a reused zero-value model use a copy unless `RETURNING` is present. [#64](https://github.com/ormy-go/ormy/pull/64) | Put key filters in `Where`. Use a fresh destination for each update that returns rows. |
| Sessions derived from one query no longer share changes to `RETURNING` columns. [#63](https://github.com/ormy-go/ormy/pull/63) [#66](https://github.com/ormy-go/ormy/pull/66) | Specify the columns each session needs. |
| `FindInBatches` returns `ormy.ErrInvalidBatchSize` for sizes below one. [#56](https://github.com/ormy-go/ormy/pull/56) | Validate the size before calling it and check the returned error. |
| Generic `Set(...).Update(ctx)` runs pointer-receiver hooks. [#57](https://github.com/ormy-go/ormy/pull/57) | Remove duplicate validation or side effects you added to compensate for skipped hooks. |
| `DB.Scan` honors the logger's `ParameterizedQueries` setting. [#60](https://github.com/ormy-go/ormy/pull/60) | If you enable it, expect placeholders in logs and update log assertions accordingly. |

### Schema changes

- PostgreSQL `AutoMigrate` can apply declared precision to an unconstrained `numeric` column.
  Check existing values for rounding and overflow before deploying. [#21](https://github.com/ormy-go/ormy/pull/21)
- The PostgreSQL driver reports an error when another table already uses the requested
  unique index name. Give the index a distinct name and verify it exists after migration.
  [#73](https://github.com/ormy-go/ormy/pull/73) [postgres PR 4](https://github.com/ormy-go/postgres/pull/4)
- `ParseIndexes` caches its result on the schema. Treat returned indexes as read-only.
  Copy any index and field slices you need to change. [#25](https://github.com/ormy-go/ormy/pull/25)

## v0.2.0

### Which rows match

| What changed | What to check in your code |
| --- | --- |
| After `Where(a).Or(b)`, a record key or inline condition now limits the whole group. [#105](https://github.com/ormy-go/ormy/pull/105) | Expect `(a OR b) AND key` for reads, updates and deletes. If you need different grouping, express it explicitly. Plugin authors can use `Statement.AddConditions` to restrict both branches. |
| `FindInBatches` applies the paging key to both branches of an OR. [#103](https://github.com/ormy-go/ormy/pull/103) | Check that each key appears once. Remove workarounds that stopped a loop on repeated rows. |
| Conditions with tabs or line breaks next to AND or OR keep their grouping. [#104](https://github.com/ormy-go/ormy/pull/104) | Check multiline filters together with later predicates, including soft delete. |
| `Not` preserves grouping for string expressions within an OR and negates an explicit AND group as a whole. [#102](https://github.com/ormy-go/ormy/pull/102) [#111](https://github.com/ormy-go/ormy/pull/111) | `NOT (a AND b)` includes rows matching only one condition. To exclude either match, write two separate negations. |
| Negated equality with a supported empty typed slice generates `IS NOT NULL`. [#100](https://github.com/ormy-go/ormy/pull/100) | If an empty exclusion list should include NULLs too, omit the filter. Raw `NOT IN ?` is a separate SQL expression. |
| `Count` applies scopes before it inspects ordering and grouping. [#108](https://github.com/ormy-go/ormy/pull/108) | Check scoped counts with and without `Group`. Remove manual ordering workarounds for ungrouped counts. |

### Writes and generated IDs

**Map updates.** `Update`, `UpdateColumn`, `Updates(map)` and `UpdateColumns(map)`
save only associations named by the map or by `Select`. Updating one column no longer writes back every loaded child.
If you intend to save the loaded pets too, select both the column and the association. [#110](https://github.com/ormy-go/ormy/pull/110)

```go
err := db.Model(&user).Select("age", "Pets").Updates(map[string]any{"age": 42}).Error
```

**MySQL batch upserts.** With `UpdateAll` or `DoUpdates`, if all inputs need generated
keys and the affected row count differs from the batch size, ormy leaves the IDs
unset. Counts alone cannot identify every conflict, especially in batches that mix
explicit and generated keys or when the DSN sets `clientFoundRows=true`. Fetch IDs by a unique key before using them in later writes. [#106](https://github.com/ormy-go/ormy/pull/106)

### Drivers, plugins and optional tools

- MySQL driver v0.1.1 supports `Offset` without an explicit `Limit`. Remove any dummy
  limit. For batch `DoNothing`, the driver avoids assigning the auto-increment column
  when a suitable alternative exists. Retest duplicates within a single batch.
  [mysql PR 6](https://github.com/ormy-go/mysql/pull/6) [mysql PR 7](https://github.com/ormy-go/mysql/pull/7)
- Switch to the [ormy plugin imports](README.md#moving-from-gorm) and regenerate code with
  ormy's gen. These packages require ormy v0.2.0. The original gorm plugins
  import a different DB type. The ormy version of gentool has no ClickHouse driver. With soft_delete, a record key now
  restricts both OR branches. With hints, an index hint no longer panics on an update
  with an otherwise empty FROM clause. [#54](https://github.com/ormy-go/ormy/issues/54) [#115](https://github.com/ormy-go/ormy/pull/115)
- Query counting and caller comments are opt-in. If you enable comments, review path exposure
  in database logs and prepared statement cache growth. SQL Server inserts need driver
  v0.1.1 for comments. See [query diagnostics](README.md#documentation), [#77](https://github.com/ormy-go/ormy/pull/77), [#112](https://github.com/ormy-go/ormy/pull/112)
  and [sqlserver PR 5](https://github.com/ormy-go/sqlserver/pull/5).
- [ormyvet](README.md#catching-sql-injection) runs separately from the library. Review
  dynamic SQL before adding it to CI. [#114](https://github.com/ormy-go/ormy/pull/114)

## Unreleased

These changes are on `main` after v0.2.0. Check them if you test a development build.

| What changed | What to check in your code |
| --- | --- |
| `AutoMigrate` discovers many-to-many targets with `constraint:-`. [#150](https://github.com/ormy-go/ormy/pull/150) | Check for newly created tables. The tag still disables the constraint. |
| PostgreSQL `@>`, `@@` and `<@` keep positional placeholders in order. A tab terminates a named parameter. [#151](https://github.com/ormy-go/ormy/pull/151) [#156](https://github.com/ormy-go/ormy/pull/156) [#161](https://github.com/ormy-go/ormy/pull/161) | Retest compact JSON and full-text queries and tab-separated SQL. |
| Named floats retain precision in SQL logs. [#152](https://github.com/ormy-go/ormy/pull/152) | Update log snapshots that expect six decimal places. |
| The unixtime serializer clears stale values on NULL. [#154](https://github.com/ormy-go/ormy/pull/154) | Handle zero or a nil pointer after a reload. |
| Nil entries in association slices return `ErrInvalidData`. [#155](https://github.com/ormy-go/ormy/pull/155) | Validate slice elements and check the write error. |
| `Joins` and `InnerJoins` apply scopes on their conditions. [#159](https://github.com/ormy-go/ormy/pull/159) | Check which records match and handle errors returned by scopes. |
| `Limit(0)` replaces an earlier limit. [#160](https://github.com/ormy-go/ormy/pull/160) | Use `Limit(-1)` to cancel a limit. SQL Server rejects a zero fetch size. |
| Non-ASCII names keep complete characters. [#162](https://github.com/ormy-go/ormy/pull/162) | Compare inferred names with existing tables and columns before migration. Pin legacy names explicitly if needed. |
| `CreateInBatches` accepts a pointer to an array. [#163](https://github.com/ormy-go/ormy/pull/163) | Pass an addressable array so ormy can fill generated IDs. |
| Parenthesized placeholders bind byte slices as one value and expand pointers to ordinary slices. [#165](https://github.com/ormy-go/ormy/pull/165) [#166](https://github.com/ormy-go/ormy/pull/166) | Pass a binary value for blobs and a list of IDs for `IN (?)`. |
| `Count` strips a simple column alias, `First` preserves expression ordering, and `Distinct()` applies to all columns by default. [#169](https://github.com/ormy-go/ormy/pull/169) [#170](https://github.com/ormy-go/ormy/pull/170) [#171](https://github.com/ormy-go/ormy/pull/171) | Check nullable column counts, which row sorts first and whether duplicates should remain. |
| Composite keys preserve component boundaries. SQL Server preloads match each key as a group of comparisons. [#157](https://github.com/ormy-go/ormy/pull/157) | Verify each parent receives its own children, including keys containing underscores. |
| Map deletes accept field or column names. An incomplete composite key returns `ErrMissingWhereClause`, even with another filter. [#164](https://github.com/ormy-go/ormy/pull/164) [#175](https://github.com/ormy-go/ormy/pull/175) | Supply every key component, including explicit zero values, or express a bulk delete with `Where` and a model. |

- Generic chains now offer `UpdatesMap(ctx, map[string]any{"age": 0, "active": false})` for explicit zero-value updates. Existing struct-based `Updates` is unchanged. Custom implementations of the generic `CreateInterface` or `ChainInterface` need to implement the added method. See [#120](https://github.com/ormy-go/ormy/issues/120).
