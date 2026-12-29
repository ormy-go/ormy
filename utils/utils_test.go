package utils

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIsInvalidDBNameChar(t *testing.T) {
	for _, db := range []string{"db", "dbName", "db_name", "db1", "1dbname", "db$name"} {
		if fields := strings.FieldsFunc(db, IsInvalidDBNameChar); len(fields) != 1 {
			t.Fatalf("failed to parse db name %v", db)
		}
	}
}

func TestCheckTruth(t *testing.T) {
	checkTruthTests := []struct {
		v   string
		out bool
	}{
		{"123", true},
		{"true", true},
		{"", false},
		{"false", false},
		{"False", false},
		{"FALSE", false},
		{"\u0046alse", false},
	}

	for _, test := range checkTruthTests {
		t.Run(test.v, func(t *testing.T) {
			if out := CheckTruth(test.v); out != test.out {
				t.Errorf("CheckTruth(%s) want: %t, got: %t", test.v, test.out, out)
			}
		})
	}
}

func TestToStringKey(t *testing.T) {
	cases := []struct {
		values []interface{}
		key    string
	}{
		{[]interface{}{"a"}, "a"},
		{[]interface{}{1, 2, 3}, "1_2_3"},
		{[]interface{}{1, nil, 3}, "1_nil_3"},
		{[]interface{}{[]interface{}{1, 2, 3}}, "[1 2 3]"},
		{[]interface{}{[]interface{}{"1", "2", "3"}}, "[1 2 3]"},
		{[]interface{}{[]interface{}{"1", nil, "3"}}, "[1 <nil> 3]"},
		{[]interface{}{"a_b"}, "a_b"},
		{[]interface{}{`a\b`}, `a\b`},
	}
	for _, c := range cases {
		if key := ToStringKey(c.values...); key != c.key {
			t.Errorf("%v: expected %v, got %v", c.values, c.key, key)
		}
	}
}

func TestToStringKeyCompositeCollision(t *testing.T) {
	cases := []struct {
		name   string
		first  []any
		second []any
	}{
		{
			name:   "Underscore",
			first:  []any{"a_b", "c"},
			second: []any{"a", "b_c"},
		},
		{
			name:   "Backslash",
			first:  []any{`a_b\`, "c"},
			second: []any{`a\`, "b_c"},
		},
		{
			name:   "EmptyComponent",
			first:  []any{"_", ""},
			second: []any{"", "_"},
		},
		{
			name:   "MultipleComponents",
			first:  []any{"a_b", "c", "d"},
			second: []any{"a", "b_c", "d"},
		},
		{
			name:   "Unicode",
			first:  []any{"é_a", "b"},
			second: []any{"é", "a_b"},
		},
		{
			name:   "ByteSlice",
			first:  []any{[]byte("a_b"), []byte("c")},
			second: []any{[]byte("a"), []byte("b_c")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key1 := ToStringKey(tc.first...)
			key2 := ToStringKey(tc.second...)

			if key1 == key2 {
				t.Fatalf("distinct composite keys produced the same key %q", key1)
			}
		})
	}
}

func BenchmarkToStringKeyComposite(b *testing.B) {
	cases := []struct {
		name   string
		values []any
	}{
		{
			name:   "SingleKey",
			values: []any{"abc"},
		},
		{
			name:   "NumericComposite",
			values: []any{uint(123), uint(456)},
		},
		{
			name:   "PlainComposite",
			values: []any{"abc", "def"},
		},
		{
			name:   "Underscore",
			values: []any{"a_b", "c"},
		},
		{
			name:   "Backslash",
			values: []any{`a\b`, "c"},
		},
		{
			name:   "Mixed",
			values: []any{`a_b\`, "c_d"},
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				ToStringKey(tc.values...)
			}
		})
	}
}

// reflectStringKey is how ToStringKey formatted every integer type except uint
// before the fast paths. They must give the same key.
func reflectStringKey(value any) string {
	vv := reflect.ValueOf(value)
	if vv.IsValid() && !vv.IsZero() {
		return fmt.Sprint(reflect.Indirect(vv).Interface())
	}
	return "nil"
}

func TestToStringKeyIntegers(t *testing.T) {
	values := []any{
		int(0), int(-1), int(42), int(math.MinInt), int(math.MaxInt),
		int8(0), int8(-7), int8(math.MinInt8), int8(math.MaxInt8),
		int16(0), int16(-300), int16(math.MinInt16), int16(math.MaxInt16),
		int32(0), int32(-70000), int32(math.MinInt32), int32(math.MaxInt32),
		int64(0), int64(-1), int64(123456789012), int64(math.MinInt64), int64(math.MaxInt64),
		uint8(0), uint8(1), uint8(math.MaxUint8),
		uint16(0), uint16(500), uint16(math.MaxUint16),
		uint32(0), uint32(70000), uint32(math.MaxUint32),
		uint64(0), uint64(1), uint64(math.MaxUint64),
	}
	for _, v := range values {
		want := reflectStringKey(v)
		if got := ToStringKey(v); got != want {
			t.Errorf("%T(%v): expected %q, got %q", v, v, want, got)
		}
	}

	// Spot checks of the expected text, including zero.
	cases := []struct {
		value any
		key   string
	}{
		{int64(0), "nil"},
		{uint64(0), "nil"},
		{int8(-128), "-128"},
		{int64(math.MinInt64), "-9223372036854775808"},
		{uint64(math.MaxUint64), "18446744073709551615"},
		{uint(0), "0"}, // unchanged: the uint fast path always gave "0"
		{sql.NullInt64{Int64: 7, Valid: true}, "7"},
		{[]any{int64(1), uint32(2)}, "[1 2]"},
	}
	for _, c := range cases {
		if got := ToStringKey(c.value); got != c.key {
			t.Errorf("%T(%v): expected %q, got %q", c.value, c.value, c.key, got)
		}
	}
	if got := ToStringKey(int64(1), uint16(2)); got != "1_2" {
		t.Errorf("composite: expected %q, got %q", "1_2", got)
	}
}

func BenchmarkToStringKeyIntegers(b *testing.B) {
	cases := []struct {
		name  string
		value any
	}{
		{"uint", uint(123456)},
		{"int", int(123456)},
		{"int32", int32(123456)},
		{"int64", int64(123456)},
		{"uint64", uint64(123456)},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ToStringKey(tc.value)
			}
		})
	}
}

func TestContains(t *testing.T) {
	containsTests := []struct {
		name  string
		elems []string
		elem  string
		out   bool
	}{
		{"exists", []string{"1", "2", "3"}, "1", true},
		{"not exists", []string{"1", "2", "3"}, "4", false},
	}
	for _, test := range containsTests {
		t.Run(test.name, func(t *testing.T) {
			if out := Contains(test.elems, test.elem); test.out != out {
				t.Errorf("Contains(%v, %s) want: %t, got: %t", test.elems, test.elem, test.out, out)
			}
		})
	}
}

type ModifyAt sql.NullTime

// Value return a Unix time.
func (n ModifyAt) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.Time.Unix(), nil
}

func TestAssertEqual(t *testing.T) {
	now := time.Now()
	assertEqualTests := []struct {
		name     string
		src, dst interface{}
		out      bool
	}{
		{"error equal", errors.New("1"), errors.New("1"), true},
		{"error not equal", errors.New("1"), errors.New("2"), false},
		{"driver.Valuer equal", ModifyAt{Time: now, Valid: true}, ModifyAt{Time: now, Valid: true}, true},
		{"driver.Valuer not equal", ModifyAt{Time: now, Valid: true}, ModifyAt{Time: now.Add(time.Second), Valid: true}, false},
		{"driver.Valuer equal (ptr to nil ptr)", (*ModifyAt)(nil), &ModifyAt{}, false},
	}
	for _, test := range assertEqualTests {
		t.Run(test.name, func(t *testing.T) {
			if out := AssertEqual(test.src, test.dst); test.out != out {
				t.Errorf("AssertEqual(%v, %v) want: %t, got: %t", test.src, test.dst, test.out, out)
			}
		})
	}
}

func TestToString(t *testing.T) {
	tests := []struct {
		name string
		in   interface{}
		out  string
	}{
		{"int", math.MaxInt64, "9223372036854775807"},
		{"int8", int8(math.MaxInt8), "127"},
		{"int16", int16(math.MaxInt16), "32767"},
		{"int32", int32(math.MaxInt32), "2147483647"},
		{"int64", int64(math.MaxInt64), "9223372036854775807"},
		{"uint", uint(math.MaxUint64), "18446744073709551615"},
		{"uint8", uint8(math.MaxUint8), "255"},
		{"uint16", uint16(math.MaxUint16), "65535"},
		{"uint32", uint32(math.MaxUint32), "4294967295"},
		{"uint64", uint64(math.MaxUint64), "18446744073709551615"},
		{"string", "abc", "abc"},
		{"other", true, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if out := ToString(test.in); test.out != out {
				t.Fatalf("ToString(%v) want: %s, got: %s", test.in, test.out, out)
			}
		})
	}
}

func TestRTrimSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		trimLen  int
		expected []int
	}{
		{
			name:     "Trim two elements from end",
			input:    []int{1, 2, 3, 4, 5},
			trimLen:  2,
			expected: []int{1, 2, 3},
		},
		{
			name:     "Trim entire slice",
			input:    []int{1, 2, 3},
			trimLen:  3,
			expected: []int{},
		},
		{
			name:     "Trim length greater than slice length",
			input:    []int{1, 2, 3},
			trimLen:  5,
			expected: []int{},
		},
		{
			name:     "Zero trim length",
			input:    []int{1, 2, 3},
			trimLen:  0,
			expected: []int{1, 2, 3},
		},
		{
			name:     "Trim one element from end",
			input:    []int{1, 2, 3},
			trimLen:  1,
			expected: []int{1, 2},
		},
		{
			name:     "Empty slice",
			input:    []int{},
			trimLen:  2,
			expected: []int{},
		},
		{
			name:     "Negative trim length (should be treated as zero)",
			input:    []int{1, 2, 3},
			trimLen:  -1,
			expected: []int{1, 2, 3},
		},
	}

	for _, testcase := range tests {
		t.Run(testcase.name, func(t *testing.T) {
			result := RTrimSlice(testcase.input, testcase.trimLen)
			if !AssertEqual(result, testcase.expected) {
				t.Errorf("RTrimSlice(%v, %d) = %v; want %v", testcase.input, testcase.trimLen, result, testcase.expected)
			}
		})
	}
}

//go:noinline
func fileWithLineNumWrappedInnerForTest() string {
	return FileWithLineNum()
}

//go:noinline
func fileWithLineNumWrappedOuterForTest() (got, want string) {
	_, file, line, _ := runtime.Caller(0)
	got = filepath.ToSlash(fileWithLineNumWrappedInnerForTest())
	want = fmt.Sprintf("%s:%d", filepath.ToSlash(file), line+1)
	return got, want
}

func TestFileWithLineNumWrappedCallRegression(t *testing.T) {
	got, want := fileWithLineNumWrappedOuterForTest()
	if got != want {
		t.Fatalf("FileWithLineNum wrapped caller mismatch, got %s, want %s", got, want)
	}
}
