package utils

import (
	"unsafe"
)

func BytesToStringUnsafe(bytes []byte) string {
	// #nosec G103
	return *(*string)(unsafe.Pointer(&bytes))
}

func StringToBytesUnsafe(s string) []byte {
	// #nosec G103
	return unsafe.Slice(unsafe.StringData(s), len(s))
}
