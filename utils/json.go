package utils

import (
	"os"
	"github.com/bytedance/sonic"
)

// JsonBytes marshals v to JSON and returns its bytes represenation in case of success. Otherwise, non-nil error will be returned.
func JsonBytes(v any) ([]byte, error) {
	return sonic.Marshal(v)
}

// JsonBytes marshals v to JSON and returns its string represenation in case of success. Otherwise, non-nil error will be returned.
func JsonStr(v any) (string, error) {
	return sonic.MarshalString(v)
}

func JsonToFile[D []byte | string](path string, perms os.FileMode, v any, marshal func(v any) (D, error), write func(path string, perms os.FileMode, data D) error) error {
	d, err := marshal(v)

	if err != nil {
		return err
	}

	if err := write(path, perms, d); err != nil {
		return err
	}

	return nil
}

// JsonBytesToFile marshals v to JSON and saves resulting bytes represenation into the file under path specified in case of success. Otherwise, non-nil error will be returned. Non-existent parent directories are recursively created.
func JsonBytesToFile(path string, perms os.FileMode, v any) error {
	return JsonToFile(path, perms, v, JsonBytes, WriteFileBytes)
}

// JsonStrToFile marshals v to JSON and saves resulting string represenation into the file under path specified in case of success. Otherwise, non-nil error will be returned. Non-existent parent directories are recursively created.
func JsonStrToFile(path string, perms os.FileMode, v any) error {
	return JsonToFile(path, perms, v, JsonStr, WriteFileString)
}

// JsonParseBytes tries to parse JSON bytes into the target T. In case of failure, non-nil error will be returned.
func JsonParseBytes[T any](source []byte, target *T) (*T, error) {
	return target, sonic.Unmarshal(source, target)
}

// JsonParseStr tries to parse JSON string into the target T. In case of failure, non-nil error will be returned.
func JsonParseStr[T any](source string, target *T) (*T, error) {
	return target, sonic.UnmarshalString(source, target)
}

// JsonParseBytesFromFile loads and tries to parse JSON bytes from the file under path specified into the target T. In case of failure, non-nil error will be returned.
func JsonParseBytesFromFile[T any](path string, target *T) (*T, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return target, err
	}

	return JsonParseBytes(data, target)
}
