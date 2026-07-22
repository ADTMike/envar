package envar

import (
	"reflect"
	"testing"
	"time"
)

func TestConvertString(t *testing.T) {
	var field reflect.Value
	var s string
	field = reflect.ValueOf(&s).Elem()

	if err := convert("hello", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s != "hello" {
		t.Fatalf("got %q, want %q", s, "hello")
	}
}

func TestConvertInt(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{"positive", "42", 42, false},
		{"negative", "-10", -10, false},
		{"zero", "0", 0, false},
		{"invalid", "abc", 0, true},
		{"float", "3.14", 0, true},
		{"overflow", "99999999999999999999", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i int
			field := reflect.ValueOf(&i).Elem()
			err := convert(tt.input, field)
			if (err != nil) != tt.wantErr {
				t.Fatalf("convert(%q) error = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && int64(i) != tt.want {
				t.Fatalf("convert(%q) = %d, want %d", tt.input, i, tt.want)
			}
		})
	}
}

func TestConvertInt8(t *testing.T) {
	var i int8
	field := reflect.ValueOf(&i).Elem()
	if err := convert("127", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i != 127 {
		t.Fatalf("got %d, want 127", i)
	}
}

func TestConvertInt16(t *testing.T) {
	var i int16
	field := reflect.ValueOf(&i).Elem()
	if err := convert("32000", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i != 32000 {
		t.Fatalf("got %d, want 32000", i)
	}
}

func TestConvertInt32(t *testing.T) {
	var i int32
	field := reflect.ValueOf(&i).Elem()
	if err := convert("2000000", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i != 2000000 {
		t.Fatalf("got %d, want 2000000", i)
	}
}

func TestConvertInt64(t *testing.T) {
	var i int64
	field := reflect.ValueOf(&i).Elem()
	if err := convert("9999999999", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i != 9999999999 {
		t.Fatalf("got %d, want 9999999999", i)
	}
}

func TestConvertUint(t *testing.T) {
	var u uint
	field := reflect.ValueOf(&u).Elem()
	if err := convert("42", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 42 {
		t.Fatalf("got %d, want 42", u)
	}
}

func TestConvertUint8(t *testing.T) {
	var u uint8
	field := reflect.ValueOf(&u).Elem()
	if err := convert("255", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 255 {
		t.Fatalf("got %d, want 255", u)
	}
}

func TestConvertUint16(t *testing.T) {
	var u uint16
	field := reflect.ValueOf(&u).Elem()
	if err := convert("65535", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 65535 {
		t.Fatalf("got %d, want 65535", u)
	}
}

func TestConvertUint32(t *testing.T) {
	var u uint32
	field := reflect.ValueOf(&u).Elem()
	if err := convert("4294967295", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 4294967295 {
		t.Fatalf("got %d, want 4294967295", u)
	}
}

func TestConvertUint64(t *testing.T) {
	var u uint64
	field := reflect.ValueOf(&u).Elem()
	if err := convert("18446744073709551615", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 18446744073709551615 {
		t.Fatalf("got %d, want 18446744073709551615", u)
	}
}

func TestConvertBool(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"true", true},
		{"false", false},
		{"1", true},
		{"0", false},
		{"TRUE", true},
		{"FALSE", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var b bool
			field := reflect.ValueOf(&b).Elem()
			if err := convert(tt.input, field); err != nil {
				t.Fatalf("convert(%q) unexpected error: %v", tt.input, err)
			}
			if b != tt.want {
				t.Fatalf("convert(%q) = %v, want %v", tt.input, b, tt.want)
			}
		})
	}
}

func TestConvertBoolInvalid(t *testing.T) {
	var b bool
	field := reflect.ValueOf(&b).Elem()
	if err := convert("notabool", field); err == nil {
		t.Fatal("expected error for invalid bool")
	}
}

func TestConvertFloat32(t *testing.T) {
	var f float32
	field := reflect.ValueOf(&f).Elem()
	if err := convert("3.14", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f < 3.13 || f > 3.15 {
		t.Fatalf("got %f, want ~3.14", f)
	}
}

func TestConvertFloat64(t *testing.T) {
	var f float64
	field := reflect.ValueOf(&f).Elem()
	if err := convert("3.141592653589793", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f != 3.141592653589793 {
		t.Fatalf("got %f, want 3.141592653589793", f)
	}
}

func TestConvertFloatInvalid(t *testing.T) {
	var f float64
	field := reflect.ValueOf(&f).Elem()
	if err := convert("notafloat", field); err == nil {
		t.Fatal("expected error for invalid float")
	}
}

func TestConvertComplex64(t *testing.T) {
	var c complex64
	field := reflect.ValueOf(&c).Elem()
	if err := convert("(1+2i)", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if real(complex128(c)) != 1 || imag(complex128(c)) != 2 {
		t.Fatalf("got %v, want (1+2i)", c)
	}
}

func TestConvertComplex128(t *testing.T) {
	var c complex128
	field := reflect.ValueOf(&c).Elem()
	if err := convert("(3+4i)", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if real(c) != 3 || imag(c) != 4 {
		t.Fatalf("got %v, want (3+4i)", c)
	}
}

func TestConvertComplexInvalid(t *testing.T) {
	var c complex128
	field := reflect.ValueOf(&c).Elem()
	if err := convert("notacomplex", field); err == nil {
		t.Fatal("expected error for invalid complex")
	}
}

func TestConvertDuration(t *testing.T) {
	var d time.Duration
	field := reflect.ValueOf(&d).Elem()
	if err := convert("30s", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 30*time.Second {
		t.Fatalf("got %v, want 30s", d)
	}
}

func TestConvertDurationMinutes(t *testing.T) {
	var d time.Duration
	field := reflect.ValueOf(&d).Elem()
	if err := convert("5m", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 5*time.Minute {
		t.Fatalf("got %v, want 5m", d)
	}
}

func TestConvertDurationInvalid(t *testing.T) {
	var d time.Duration
	field := reflect.ValueOf(&d).Elem()
	if err := convert("notaduration", field); err == nil {
		t.Fatal("expected error for invalid duration")
	}
}

func TestConvertSlice(t *testing.T) {
	var s []string
	field := reflect.ValueOf(&s).Elem()
	if err := convert("a,b,c", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s) != 3 || s[0] != "a" || s[1] != "b" || s[2] != "c" {
		t.Fatalf("got %v, want [a b c]", s)
	}
}

func TestConvertSliceWithSpaces(t *testing.T) {
	var s []string
	field := reflect.ValueOf(&s).Elem()
	if err := convert(" a , b , c ", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s) != 3 || s[0] != "a" || s[1] != "b" || s[2] != "c" {
		t.Fatalf("got %v, want [a b c]", s)
	}
}

func TestConvertSliceSingleElement(t *testing.T) {
	var s []string
	field := reflect.ValueOf(&s).Elem()
	if err := convert("only", field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s) != 1 || s[0] != "only" {
		t.Fatalf("got %v, want [only]", s)
	}
}

func TestConvertSliceUnsupportedElementType(t *testing.T) {
	var s []int
	field := reflect.ValueOf(&s).Elem()
	if err := convert("1,2,3", field); err == nil {
		t.Fatal("expected error for unsupported slice element type")
	}
}

func TestConvertUnsupportedType(t *testing.T) {
	var ch chan int
	field := reflect.ValueOf(&ch).Elem()
	if err := convert("value", field); err == nil {
		t.Fatal("expected error for unsupported type")
	}
}
