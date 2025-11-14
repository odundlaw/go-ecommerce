// Package helpers where all helper files is located
package helpers

import "strconv"

func ParseParams[T any](args string, fallback T) T {
	if args == "" {
		return fallback
	}

	switch any(fallback).(type) {
	case int:
		if i, err := strconv.Atoi(args); err == nil {
			return any(i).(T)
		}
	case string:
		return any(args).(T)
	case bool:
		if i, err := strconv.ParseBool(args); err == nil {
			return any(i).(T)
		}
	}

	return fallback
}

//	type Number interface {
//		int | float64 | int32
//	}
//
//	func Sum[T Number](nums []T) T {
//		var total T
//		for _, n := range nums {
//			total += n
//		}
//
//		return total
//	}
// func FindIndex[T comparable](s []T, val T) int {
// 	for i, v := range s {
// 		if val == v {
// 			return i
// 		}
// 	}
//
// 	return -1
// }
