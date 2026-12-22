package schema

import (
	"context"
	"math"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestUnixSecondSerializer_Value(t *testing.T) {
	var (
		intValue      = math.MaxInt64
		int8Value     = int8(math.MaxInt8)
		int16Value    = int16(math.MaxInt16)
		int32Value    = int32(math.MaxInt32)
		int64Value    = int64(math.MaxInt64)
		uintValue     = uint(math.MaxInt64)
		uint8Value    = uint8(math.MaxUint8)
		uint16Value   = uint16(math.MaxUint16)
		uint32Value   = uint32(math.MaxUint32)
		uint64Value   = uint64(math.MaxInt64)
		maxInt64Plus1 = uint64(math.MaxInt64 + 1)

		intPtrValue      = &intValue
		int8PtrValue     = &int8Value
		int16PtrValue    = &int16Value
		int32PtrValue    = &int32Value
		int64PtrValue    = &int64Value
		uintPtrValue     = &uintValue
		uint8PtrValue    = &uint8Value
		uint16PtrValue   = &uint16Value
		uint32PtrValue   = &uint32Value
		uint64PtrValue   = &uint64Value
		maxInt64Plus1Ptr = &maxInt64Plus1
	)
	tests := []struct {
		name    string
		value   interface{}
		want    interface{}
		wantErr bool
	}{
		{
			name:    "int",
			value:   intValue,
			want:    time.Unix(int64(intValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "int8",
			value:   int8Value,
			want:    time.Unix(int64(int8Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "int16",
			value:   int16Value,
			want:    time.Unix(int64(int16Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "int32",
			value:   int32Value,
			want:    time.Unix(int64(int32Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "int64",
			value:   int64Value,
			want:    time.Unix(int64Value, 0).UTC(),
			wantErr: false,
		},
		{
			name:    "uint",
			value:   uintValue,
			want:    time.Unix(int64(uintValue), 0).UTC(), //nolint:gosec
			wantErr: false,
		},
		{
			name:    "uint8",
			value:   uint8Value,
			want:    time.Unix(int64(uint8Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "uint16",
			value:   uint16Value,
			want:    time.Unix(int64(uint16Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "uint32",
			value:   uint32Value,
			want:    time.Unix(int64(uint32Value), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "uint64",
			value:   uint64Value,
			want:    time.Unix(int64(uint64Value), 0).UTC(), //nolint:gosec
			wantErr: false,
		},
		{
			name:    "maxInt64+1",
			value:   maxInt64Plus1,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "*int",
			value:   intPtrValue,
			want:    time.Unix(int64(*intPtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*int8",
			value:   int8PtrValue,
			want:    time.Unix(int64(*int8PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*int16",
			value:   int16PtrValue,
			want:    time.Unix(int64(*int16PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*int32",
			value:   int32PtrValue,
			want:    time.Unix(int64(*int32PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*int64",
			value:   int64PtrValue,
			want:    time.Unix(*int64PtrValue, 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*uint",
			value:   uintPtrValue,
			want:    time.Unix(int64(*uintPtrValue), 0).UTC(), //nolint:gosec
			wantErr: false,
		},
		{
			name:    "*uint8",
			value:   uint8PtrValue,
			want:    time.Unix(int64(*uint8PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*uint16",
			value:   uint16PtrValue,
			want:    time.Unix(int64(*uint16PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*uint32",
			value:   uint32PtrValue,
			want:    time.Unix(int64(*uint32PtrValue), 0).UTC(),
			wantErr: false,
		},
		{
			name:    "*uint64",
			value:   uint64PtrValue,
			want:    time.Unix(int64(*uint64PtrValue), 0).UTC(), //nolint:gosec
			wantErr: false,
		},
		{
			name:    "pointer to maxInt64+1",
			value:   maxInt64Plus1Ptr,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "nil pointer",
			value:   (*int)(nil),
			want:    nil,
			wantErr: false,
		},
		{
			name:    "invalid type",
			value:   "invalid",
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnixSecondSerializer{}.Value(context.Background(), nil, reflect.Value{}, tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnixSecondSerializer.Value() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if tt.want == nil && got == nil {
				return
			}
			if tt.want == nil {
				t.Fatalf("UnixSecondSerializer.Value() = %v, want nil", got)
			}
			if got == nil {
				t.Fatalf("UnixSecondSerializer.Value() = nil, want %v", tt.want)
			}
			if gotTime, ok := got.(time.Time); !ok {
				t.Errorf("UnixSecondSerializer.Value() returned %T, expected time.Time", got)
			} else if !tt.want.(time.Time).Equal(gotTime) {
				t.Errorf("UnixSecondSerializer.Value() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnixSecondSerializerScanClearsNull(t *testing.T) {
	type stamp struct {
		Seconds int64  `gorm:"serializer:unixtime;type:datetime"`
		Pointer *int64 `gorm:"serializer:unixtime;type:datetime"`
	}

	model := stamp{}
	parsed, err := Parse(&model, &sync.Map{}, NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	dst := reflect.ValueOf(&model).Elem()
	first := time.Unix(123456, 0).UTC()

	for _, step := range []struct {
		value interface{}
		want  int64
	}{
		{first, first.Unix()},
		{nil, 0},
		{first, first.Unix()},
	} {
		for _, name := range []string{"Seconds", "Pointer"} {
			field := parsed.LookUpField(name)
			if err := field.Serializer.Scan(ctx, field, dst, step.value); err != nil {
				t.Fatalf("scan %s from %v: %v", name, step.value, err)
			}
		}

		if model.Seconds != step.want {
			t.Errorf("scan %v: Seconds = %d, want %d", step.value, model.Seconds, step.want)
		}
		if step.value == nil {
			if model.Pointer != nil {
				t.Errorf("scan NULL: Pointer = %d, want nil", *model.Pointer)
			}
		} else if model.Pointer == nil || *model.Pointer != step.want {
			t.Errorf("scan %v: Pointer = %v, want a pointer to %d", step.value, model.Pointer, step.want)
		}
	}
}

func TestUnixSecondSerializerScanNullKeepsNilEmbeddedField(t *testing.T) {
	type stamp struct {
		Seconds int64 `gorm:"serializer:unixtime;type:datetime"`
	}
	type holder struct {
		Stamp *stamp `gorm:"embedded"`
	}

	model := holder{}
	parsed, err := Parse(&model, &sync.Map{}, NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	field := parsed.LookUpField("Seconds")
	if err := field.Serializer.Scan(context.Background(), field, reflect.ValueOf(&model).Elem(), nil); err != nil {
		t.Fatal(err)
	}
	if model.Stamp != nil {
		t.Fatalf("scanning NULL allocated the embedded field: %+v", model.Stamp)
	}
}
