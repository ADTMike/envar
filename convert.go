package envar

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func convert(value string, field reflect.Value) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			durationValue, err := time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("failed to convert %q to time.Duration: %w", value, err)
			}
			field.Set(reflect.ValueOf(durationValue))
			return nil
		}
		intValue, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to convert %q to %s: %w", value, field.Type(), err)
		}
		field.SetInt(intValue)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		uintValue, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to convert %q to %s: %w", value, field.Type(), err)
		}
		field.SetUint(uintValue)
	case reflect.Bool:
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("failed to convert %q to bool: %w", value, err)
		}
		field.SetBool(boolValue)
	case reflect.Float32, reflect.Float64:
		floatValue, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("failed to convert %q to %s: %w", value, field.Type(), err)
		}
		field.SetFloat(floatValue)
	case reflect.Complex64, reflect.Complex128:
		complexValue, err := strconv.ParseComplex(value, 128)
		if err != nil {
			return fmt.Errorf("failed to convert %q to %s: %w", value, field.Type(), err)
		}
		field.SetComplex(complexValue)
	case reflect.Slice:
		if field.Type().Elem().Kind() != reflect.String {
			return fmt.Errorf("unsupported slice element type %s", field.Type().Elem())
		}
		parts := strings.Split(value, ",")
		for i, part := range parts {
			parts[i] = strings.TrimSpace(part)
		}
		field.Set(reflect.ValueOf(parts))
	default:
		return fmt.Errorf("unsupported field type %s for value %q", field.Kind(), value)
	}
	return nil
}
