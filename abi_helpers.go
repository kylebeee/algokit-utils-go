package algokit

import (
	"fmt"
	"math/big"
	"reflect"
	"strings"

	"github.com/algorand/go-algorand-sdk/v2/abi"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// ABIEncode encodes a Go value to ABI bytes according to the given type string.
func ABIEncode(abiTypeStr string, value interface{}) ([]byte, error) {
	abiType, err := abi.TypeOf(abiTypeStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ABI type %s: %w", abiTypeStr, err)
	}
	return abiType.Encode(value)
}

// ABIDecode decodes ABI bytes to a Go value according to the given type string.
func ABIDecode(abiTypeStr string, data []byte) (interface{}, error) {
	abiType, err := abi.TypeOf(abiTypeStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ABI type %s: %w", abiTypeStr, err)
	}
	return abiType.Decode(data)
}

// StructToTuple converts a Go struct to a slice of values suitable for ABI tuple encoding.
// Fields are extracted in order. The struct fields should match the ABI tuple element types.
func StructToTuple(s interface{}) ([]interface{}, error) {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", v.Kind())
	}

	result := make([]interface{}, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		result[i] = field.Interface()
	}
	return result, nil
}

// TupleToStruct populates a Go struct from a tuple (slice of values).
// The target must be a pointer to a struct.
func TupleToStruct(tuple []interface{}, target interface{}) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to struct")
	}

	structVal := v.Elem()
	if len(tuple) != structVal.NumField() {
		return fmt.Errorf("tuple has %d elements but struct has %d fields", len(tuple), structVal.NumField())
	}

	for i := 0; i < structVal.NumField(); i++ {
		field := structVal.Field(i)
		if !field.CanSet() {
			continue
		}

		val := convertABIValue(tuple[i], field.Type())
		field.Set(reflect.ValueOf(val))
	}
	return nil
}

// convertABIValue converts an ABI decoded value to the target Go type.
func convertABIValue(val interface{}, targetType reflect.Type) interface{} {
	if val == nil {
		return reflect.Zero(targetType).Interface()
	}

	v := reflect.ValueOf(val)

	// Direct assignment if types match
	if v.Type().AssignableTo(targetType) {
		return val
	}

	// Convert between numeric types
	if v.Type().ConvertibleTo(targetType) {
		return v.Convert(targetType).Interface()
	}

	// Handle *big.Int for uint128+ types
	if targetType == reflect.TypeOf((*big.Int)(nil)) {
		switch val := val.(type) {
		case uint64:
			return new(big.Int).SetUint64(val)
		case int64:
			return big.NewInt(val)
		}
	}

	// Handle address type
	if targetType == reflect.TypeOf(types.Address{}) {
		if bytes, ok := val.([]byte); ok && len(bytes) == 32 {
			var addr types.Address
			copy(addr[:], bytes)
			return addr
		}
	}

	// Handle nested struct: if target is a struct and value is []interface{}, recurse
	if targetType.Kind() == reflect.Struct {
		if tuple, ok := val.([]interface{}); ok {
			structPtr := reflect.New(targetType)
			if err := TupleToStruct(tuple, structPtr.Interface()); err == nil {
				return structPtr.Elem().Interface()
			}
		}
	}

	// Handle fixed-size byte arrays (e.g. [32]byte from ABI bytes32)
	if targetType.Kind() == reflect.Array && targetType.Elem().Kind() == reflect.Uint8 {
		if bytes, ok := val.([]byte); ok && len(bytes) == targetType.Len() {
			arr := reflect.New(targetType).Elem()
			reflect.Copy(arr, reflect.ValueOf(bytes))
			return arr.Interface()
		}
	}

	return val
}

// DecodeABIReturn decodes the raw return value from an ABI method call.
func DecodeABIReturn(returnType string, rawValue []byte) (interface{}, error) {
	if returnType == "void" || len(rawValue) == 0 {
		return nil, nil
	}

	// Strip the 4-byte return prefix if present
	if len(rawValue) >= 4 {
		rawValue = rawValue[4:]
	}

	return ABIDecode(returnType, rawValue)
}

// MethodArgsToABI converts typed struct fields into a slice suitable for ABI method call args.
func MethodArgsToABI(args interface{}, method Arc56Method) ([]interface{}, error) {
	v := reflect.ValueOf(args)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("args must be a struct, got %s", v.Kind())
	}

	result := make([]interface{}, 0, v.NumField())
	abiArgIndex := 0
	for i := 0; i < v.NumField(); i++ {
		if abiArgIndex >= len(method.Args) {
			break
		}

		argType := method.Args[abiArgIndex].Type

		// Skip transaction-type args (handled separately)
		if abi.IsTransactionType(argType) {
			continue
		}

		field := v.Field(i)
		result = append(result, field.Interface())
		abiArgIndex++
	}

	return result, nil
}

// ParseABIType parses an ABI type string, resolving struct references.
func ParseABIType(typeStr string, structs map[string][]StructField) string {
	if fields, ok := structs[typeStr]; ok {
		parts := make([]string, len(fields))
		for i, f := range fields {
			parts[i] = ParseABIType(f.Type, structs)
		}
		return "(" + strings.Join(parts, ",") + ")"
	}
	return typeStr
}
