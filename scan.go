package ormy

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/ormy-go/ormy/schema"
	"github.com/ormy-go/ormy/utils"
)

var errScanPanicked = errors.New("ormy: Scan method panicked")

var scannerType = reflect.TypeOf((*sql.Scanner)(nil)).Elem()

// scanGuard runs a destination's own Scan method. database/sql keeps the rows locked while
// Rows.Scan calls it, so a panic there leaves them locked, and the rows.Close that runs while the
// panic unwinds blocks forever. scanGuard turns the panic into an error so Rows.Scan returns and
// unlocks, and scanRow raises it again afterwards.
type scanGuard struct {
	index    int           // position in the caller's dest slice
	dest     interface{}   // the caller's destination, put back after the scan
	scanner  sql.Scanner   // set when dest is a Scanner
	ptr      reflect.Value // set when dest is a **T whose *T is a Scanner: the *T to fill
	panicked bool
	value    interface{}
}

func (g *scanGuard) Scan(src interface{}) (err error) {
	defer func() {
		if r := recover(); r != nil {
			g.panicked, g.value, err = true, r, errScanPanicked
		}
	}()
	if g.scanner != nil {
		return g.scanner.Scan(src)
	}
	// what database/sql does for a **T: nil for NULL, otherwise a new T scanned in place
	if src == nil {
		g.ptr.SetZero()
		return nil
	}
	g.ptr.Set(reflect.New(g.ptr.Type().Elem()))
	return g.ptr.Interface().(sql.Scanner).Scan(src)
}

const (
	guardNone uint8 = iota
	guardScanner
	guardPointer
)

// guardKinds caches guardKind per destination type; scans run per row, so this stays off reflect.
var guardKinds sync.Map

// guardKind reports whether database/sql would call a Scan method on a destination of type t:
// t itself is a Scanner, or t is a **T whose *T is one (struct fields are scanned that way).
func guardKind(t reflect.Type) uint8 {
	if kind, ok := guardKinds.Load(t); ok {
		return kind.(uint8)
	}
	kind := guardNone
	if t.Implements(scannerType) {
		kind = guardScanner
	} else if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Pointer && t.Elem().Implements(scannerType) {
		kind = guardPointer
	}
	guardKinds.Store(t, kind)
	return kind
}

// scanRow calls rows.Scan, re-raising a panic from a destination's Scan method only after
// Rows.Scan has released its lock, so the rows can still be closed.
func scanRow(rows Rows, dest ...interface{}) error {
	var buf [8]*scanGuard
	guards := buf[:0]
	for i, d := range dest {
		if d == nil {
			continue
		}
		var guard *scanGuard
		switch guardKind(reflect.TypeOf(d)) {
		case guardScanner:
			guard = &scanGuard{scanner: d.(sql.Scanner)}
		case guardPointer:
			v := reflect.ValueOf(d)
			if v.IsNil() {
				continue // database/sql reports the nil pointer itself
			}
			guard = &scanGuard{ptr: v.Elem()}
		default:
			continue
		}
		guard.index, guard.dest = i, d
		dest[i] = guard //nolint:gosec // G602 false positive: i comes from ranging over dest
		guards = append(guards, guard)
	}
	err := rows.Scan(dest...)
	for _, guard := range guards {
		dest[guard.index] = guard.dest // callers read their values after the scan
	}
	for _, guard := range guards {
		if guard.panicked {
			panic(guard.value)
		}
	}
	return err
}

// prepareValues prepare values slice
func prepareValues(values []interface{}, db *DB, columnTypes []*sql.ColumnType, columns []string) {
	if db.Statement.Schema != nil {
		for idx, name := range columns {
			if field := db.Statement.Schema.LookUpField(name); field != nil {
				values[idx] = reflect.New(reflect.PointerTo(field.FieldType)).Interface()
				continue
			}
			values[idx] = new(interface{})
		}
	} else if len(columnTypes) > 0 {
		for idx, columnType := range columnTypes {
			if columnType.ScanType() != nil {
				values[idx] = reflect.New(reflect.PointerTo(columnType.ScanType())).Interface()
			} else {
				values[idx] = new(interface{})
			}
		}
	} else {
		for idx := range columns {
			values[idx] = new(interface{})
		}
	}
}

// matchReturned says which input row each row returned under ON CONFLICT DO NOTHING belongs to, or -1.
// The database leaves skipped rows out and nothing says which, and a MERGE may return rows in any
// order, so a returned key goes to the input that carries it. The other rows go in order to the
// inputs without a key when the counts agree, or to all inputs in order when no key came back and
// no row was skipped.
func matchReturned(inputKeys, returnedKeys []string) []int {
	at := make([]int, len(returnedKeys))
	byKey := make(map[string]int, len(inputKeys))
	var keyless, rest []int
	for i, key := range inputKeys {
		if key == "" {
			keyless = append(keyless, i)
		} else {
			byKey[key] = i
		}
	}
	for j, key := range returnedKeys {
		if i, ok := byKey[key]; ok {
			at[j] = i
		} else {
			at[j] = -1
			rest = append(rest, j)
		}
	}
	switch {
	case len(rest) == len(keyless):
		for n, j := range rest {
			at[j] = keyless[n]
		}
	case len(rest) == len(returnedKeys) && len(returnedKeys) == len(inputKeys):
		for j := range at {
			at[j] = j
		}
	}
	return at
}

// rowKey turns a primary key value into a string to compare rows by, or "" when it is empty.
func rowKey(value interface{}) string {
	rv := reflect.Indirect(reflect.ValueOf(value))
	if !rv.IsValid() || rv.IsZero() {
		return ""
	}
	return fmt.Sprint(rv.Interface())
}

// mapKey reads a map's primary key by column or field name.
func mapKey(mapValue map[string]interface{}, pk *schema.Field) string {
	if pk == nil {
		return ""
	}
	value, ok := mapValue[pk.DBName]
	if !ok {
		value = mapValue[pk.Name]
	}
	return rowKey(value)
}

// scanReturnedStructs reads every row RETURNING gave for an insert with ON CONFLICT DO NOTHING,
// then copies each into the input row matchReturned picks.
func (db *DB) scanReturnedStructs(rows Rows, inputs reflect.Value, elemType reflect.Type, values []interface{}, fields []*schema.Field, pk *schema.Field, initialized bool) {
	var returned []reflect.Value
	for initialized || rows.Next() {
		initialized = false
		elem := reflect.New(elemType)
		db.scanIntoStruct(rows, elem, values, fields, nil, nil)
		returned = append(returned, elem)
	}
	key := func(elem reflect.Value) string {
		if pk == nil {
			return ""
		}
		value, _ := pk.ValueOf(db.Statement.Context, elem)
		return rowKey(value)
	}
	inputKeys := make([]string, inputs.Len())
	for i := range inputKeys {
		inputKeys[i] = key(inputs.Index(i))
	}
	returnedKeys := make([]string, len(returned))
	for j, elem := range returned {
		returnedKeys[j] = key(elem)
	}
	for j, i := range matchReturned(inputKeys, returnedKeys) {
		for _, field := range fields {
			if i >= 0 && field != nil {
				value, _ := field.ValueOf(db.Statement.Context, returned[j])
				db.AddError(field.Set(db.Statement.Context, inputs.Index(i), value))
			}
		}
	}
}

func scanIntoMap(mapValue map[string]interface{}, values []interface{}, columns []string) {
	for idx, column := range columns {
		if reflectValue := reflect.Indirect(reflect.Indirect(reflect.ValueOf(values[idx]))); reflectValue.IsValid() {
			mapValue[column] = reflectValue.Interface()
			if valuer, ok := mapValue[column].(driver.Valuer); ok {
				mapValue[column], _ = valuer.Value()
			} else if b, ok := mapValue[column].(sql.RawBytes); ok {
				mapValue[column] = string(b)
			}
		} else {
			mapValue[column] = nil
		}
	}
}

//nolint:cyclop // inherited from gorm, splitting it is tracked in #17
func (db *DB) scanIntoStruct(rows Rows, reflectValue reflect.Value, values []interface{}, fields []*schema.Field, joinFields [][]*schema.Field, repeated []bool) {
	for idx, field := range fields {
		if field != nil {
			values[idx] = field.NewValuePool.Get()
		} else if len(fields) == 1 {
			if reflectValue.CanAddr() {
				values[idx] = reflectValue.Addr().Interface()
			} else {
				values[idx] = reflectValue.Interface()
			}
		}
	}

	db.RowsAffected++
	db.AddError(scanRow(rows, values...))
	joinedNestedSchemaMap := make(map[string]interface{})
	for idx, field := range fields {
		if field == nil {
			continue
		}

		// A NULL in a column that repeats an earlier one, such as the right side of a LEFT JOIN with
		// SELECT *, must not wipe the value the earlier column set.
		if len(repeated) > 0 && repeated[idx] {
			if value := reflect.ValueOf(values[idx]).Elem(); value.Kind() == reflect.Pointer && value.IsNil() {
				field.NewValuePool.Put(values[idx])
				continue
			}
		}

		if len(joinFields) == 0 || len(joinFields[idx]) == 0 {
			db.AddError(field.Set(db.Statement.Context, reflectValue, values[idx]))
		} else { // joinFields count is larger than 2 when using join
			var isNilPtrValue bool
			var relValue reflect.Value
			// does not contain raw dbname
			nestedJoinSchemas := joinFields[idx][:len(joinFields[idx])-1]
			// current reflect value
			currentReflectValue := reflectValue
			fullRels := make([]string, 0, len(nestedJoinSchemas))
			for _, joinSchema := range nestedJoinSchemas {
				fullRels = append(fullRels, joinSchema.Name)
				relValue = joinSchema.ReflectValueOf(db.Statement.Context, currentReflectValue)
				if relValue.Kind() == reflect.Ptr {
					fullRelsName := utils.JoinNestedRelationNames(fullRels)
					// same nested structure
					if _, ok := joinedNestedSchemaMap[fullRelsName]; !ok {
						if value := reflect.ValueOf(values[idx]).Elem(); value.Kind() == reflect.Ptr && value.IsNil() {
							isNilPtrValue = true
							break
						}

						relValue.Set(reflect.New(relValue.Type().Elem()))
						joinedNestedSchemaMap[fullRelsName] = nil
					}
				}
				currentReflectValue = relValue
			}

			if !isNilPtrValue { // ignore if value is nil
				f := joinFields[idx][len(joinFields[idx])-1]
				db.AddError(f.Set(db.Statement.Context, relValue, values[idx]))
			}
		}

		// release data to pool
		field.NewValuePool.Put(values[idx])
	}
}

// ScanMode scan data mode
type ScanMode uint8

// scan modes
const (
	ScanInitialized         ScanMode = 1 << 0 // 1
	ScanUpdate              ScanMode = 1 << 1 // 2
	ScanOnConflictDoNothing ScanMode = 1 << 2 // 4
)

// Scan scan rows into db statement
func Scan(rows Rows, db *DB, mode ScanMode) {
	var (
		columns, _          = rows.Columns()
		values              = make([]interface{}, len(columns))
		initialized         = mode&ScanInitialized != 0
		update              = mode&ScanUpdate != 0
		onConflictDonothing = mode&ScanOnConflictDoNothing != 0
	)

	if len(db.Statement.ColumnMapping) > 0 {
		for i, column := range columns {
			v, ok := db.Statement.ColumnMapping[column]
			if ok {
				columns[i] = v
			}
		}
	}

	db.RowsAffected = 0

	switch dest := db.Statement.Dest.(type) {
	case map[string]interface{}, *map[string]interface{}:
		if initialized || rows.Next() {
			columnTypes, _ := rows.ColumnTypes()
			prepareValues(values, db, columnTypes, columns)

			db.RowsAffected++
			db.AddError(scanRow(rows, values...))

			mapValue, ok := dest.(map[string]interface{})
			if !ok {
				if v, ok := dest.(*map[string]interface{}); ok {
					if *v == nil {
						*v = map[string]interface{}{}
					}
					mapValue = *v
				}
			}
			scanIntoMap(mapValue, values, columns)
		}
	case *[]map[string]interface{}:
		columnTypes, _ := rows.ColumnTypes()
		if !update {
			*dest = (*dest)[:0] // a new result replaces the slice, as for struct slices
		}
		next := 0                             // with ScanUpdate, the input map the next returned row belongs to
		var returned []map[string]interface{} // with DO NOTHING, matched to the input maps once all are read
		for initialized || rows.Next() {
			prepareValues(values, db, columnTypes, columns)

			initialized = false
			db.RowsAffected++
			db.AddError(scanRow(rows, values...))

			// ScanUpdate (RETURNING after an insert) fills in the map the row came from.
			var mapValue map[string]interface{}
			switch {
			case !update:
				mapValue = map[string]interface{}{}
				*dest = append(*dest, mapValue)
			case onConflictDonothing:
				mapValue = map[string]interface{}{}
				returned = append(returned, mapValue)
			case next < len(*dest):
				if mapValue = (*dest)[next]; mapValue == nil {
					mapValue = map[string]interface{}{}
					(*dest)[next] = mapValue
				}
				next++
			default:
				// no input map is left for this row; appending would write past a batch's sub-slice
				continue
			}
			scanIntoMap(mapValue, values, columns)
		}
		if len(returned) > 0 {
			var pk *schema.Field
			if db.Statement.Schema != nil {
				pk = db.Statement.Schema.PrioritizedPrimaryField
			}
			inputKeys := make([]string, len(*dest))
			for i, mapValue := range *dest {
				inputKeys[i] = mapKey(mapValue, pk)
			}
			returnedKeys := make([]string, len(returned))
			for j, mapValue := range returned {
				returnedKeys[j] = mapKey(mapValue, pk)
			}
			for j, i := range matchReturned(inputKeys, returnedKeys) {
				if i >= 0 && (*dest)[i] == nil {
					(*dest)[i] = returned[j]
				} else if i >= 0 {
					maps.Copy((*dest)[i], returned[j])
				}
			}
		}
	case *int, *int8, *int16, *int32, *int64,
		*uint, *uint8, *uint16, *uint32, *uint64, *uintptr,
		*float32, *float64,
		*bool, *string, *time.Time,
		*sql.NullInt32, *sql.NullInt64, *sql.NullFloat64,
		*sql.NullBool, *sql.NullString, *sql.NullTime:
		for initialized || rows.Next() {
			initialized = false
			db.RowsAffected++
			db.AddError(scanRow(rows, dest))
		}
	default:
		var (
			fields       = make([]*schema.Field, len(columns))
			joinFields   [][]*schema.Field
			repeated     []bool // columns that share a field with an earlier column
			sch          = db.Statement.Schema
			reflectValue = db.Statement.ReflectValue
		)

		if reflectValue.Kind() == reflect.Interface {
			reflectValue = reflectValue.Elem()
		}

		reflectValueType := reflectValue.Type()
		switch reflectValueType.Kind() {
		case reflect.Array, reflect.Slice:
			reflectValueType = reflectValueType.Elem()
		}
		isPtr := reflectValueType.Kind() == reflect.Ptr
		if isPtr {
			reflectValueType = reflectValueType.Elem()
		}

		if sch != nil {
			if reflectValueType != sch.ModelType && reflectValueType.Kind() == reflect.Struct {
				sch, _ = schema.Parse(db.Statement.Dest, db.cacheStore, db.NamingStrategy)
			}

			if len(columns) == 1 {
				// Is Pluck
				if _, ok := reflect.New(reflectValueType).Interface().(sql.Scanner); (reflectValueType != sch.ModelType && ok) || // is scanner
					reflectValueType.Kind() != reflect.Struct || // is not struct
					sch.ModelType.ConvertibleTo(schema.TimeReflectType) { // is time
					sch = nil
				}
			}

			// Not Pluck
			if sch != nil {
				matchedFieldCount := make(map[string]int, len(columns))
				for idx, column := range columns {
					if field := sch.LookUpField(column); field != nil && field.Readable {
						fields[idx] = field
						if count, ok := matchedFieldCount[column]; ok {
							// handle duplicate fields
							shared := true
							for _, selectField := range sch.Fields {
								if selectField.DBName == column && selectField.Readable {
									if count == 0 {
										matchedFieldCount[column]++
										fields[idx] = selectField
										shared = false
										break
									}
									count--
								}
							}
							if shared {
								if repeated == nil {
									repeated = make([]bool, len(columns))
								}
								repeated[idx] = true
							}
						} else {
							matchedFieldCount[column] = 1
						}
					} else if names := utils.SplitNestedRelationName(column); len(names) > 1 { // has nested relation
						aliasName := utils.JoinNestedRelationNames(names[0 : len(names)-1])
						for _, join := range db.Statement.Joins {
							if join.Alias == aliasName {
								names = append(strings.Split(join.Name, "."), names[len(names)-1])
								break
							}
						}

						if rel, ok := sch.Relationships.Relations[names[0]]; ok {
							subNameCount := len(names)
							// nested relation fields
							relFields := make([]*schema.Field, 0, subNameCount-1)
							relFields = append(relFields, rel.Field)
							for _, name := range names[1 : subNameCount-1] {
								rel = rel.FieldSchema.Relationships.Relations[name]
								relFields = append(relFields, rel.Field)
							}
							// latest name is raw dbname
							dbName := names[subNameCount-1]
							if field := rel.FieldSchema.LookUpField(dbName); field != nil && field.Readable {
								fields[idx] = field

								if len(joinFields) == 0 {
									joinFields = make([][]*schema.Field, len(columns))
								}
								relFields = append(relFields, field)
								joinFields[idx] = relFields
								continue
							}
						}
						var val interface{}
						values[idx] = &val
					} else {
						var val interface{}
						values[idx] = &val
					}
				}
			}
		}

		switch reflectValue.Kind() {
		case reflect.Slice, reflect.Array:
			var (
				elem        reflect.Value
				isArrayKind = reflectValue.Kind() == reflect.Array
			)

			if !update || reflectValue.Len() == 0 {
				update = false
				if isArrayKind {
					db.Statement.ReflectValue.Set(reflect.Zero(reflectValue.Type()))
				} else {
					// if the slice cap is externally initialized, the externally initialized slice is directly used here
					if reflectValue.Cap() == 0 {
						db.Statement.ReflectValue.Set(reflect.MakeSlice(reflectValue.Type(), 0, 20))
					} else {
						reflectValue.SetLen(0)
						db.Statement.ReflectValue.Set(reflectValue)
					}
				}
			}

			if update && onConflictDonothing {
				var pk *schema.Field
				if sch != nil {
					pk = sch.PrioritizedPrimaryField
				}
				db.scanReturnedStructs(rows, reflectValue, reflectValueType, values, fields, pk, initialized)
				break
			}

			for initialized || rows.Next() {
				initialized = false

				if update {
					if int(db.RowsAffected) >= reflectValue.Len() {
						return
					}
					elem = reflectValue.Index(int(db.RowsAffected))
				} else {
					elem = reflect.New(reflectValueType)
				}

				db.scanIntoStruct(rows, elem, values, fields, joinFields, repeated)

				if !update {
					if !isPtr {
						elem = elem.Elem()
					}
					if isArrayKind {
						if reflectValue.Len() >= int(db.RowsAffected) {
							reflectValue.Index(int(db.RowsAffected - 1)).Set(elem)
						}
					} else {
						reflectValue = reflect.Append(reflectValue, elem)
					}
				}
			}

			if !update {
				db.Statement.ReflectValue.Set(reflectValue)
			}
		case reflect.Struct, reflect.Ptr:
			if initialized || rows.Next() {
				if mode == ScanInitialized && reflectValue.Kind() == reflect.Struct {
					db.Statement.ReflectValue.Set(reflect.Zero(reflectValue.Type()))
				}
				db.scanIntoStruct(rows, reflectValue, values, fields, joinFields, repeated)
			}
		default:
			db.AddError(scanRow(rows, dest))
		}
	}

	if err := rows.Err(); err != nil && err != db.Error {
		db.AddError(err)
	}

	if db.RowsAffected == 0 && db.Statement.RaiseErrorOnNotFound && db.Error == nil {
		db.AddError(ErrRecordNotFound)
	}
}
