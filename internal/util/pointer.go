// Package util 提供少量可复用的基础函数
package util

// DerefOr 返回指针指向的值；指针为空时返回备用值
func DerefOr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}
