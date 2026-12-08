package tools

import "fmt"

func Map[T any, U any](l []T, f func(T) U) []U {
	r := make([]U, len(l))
	for i, v := range l {
		r[i] = f(v)
	}
	return r
}

func FlatMap[T any, U any](l []T, f func(T) []U) []U {
	var r []U
	for _, v := range l {
		items := f(v)
		r = append(r, items...)
	}
	return r
}

func AnyOf[T any](l []T, f func(T) bool) bool {
	for _, v := range l {
		if f(v) {
			return true
		}
	}
	return false
}

func BuildProblemPath(number string, example bool) string {
	problemType := "problem"
	if example {
		problemType = "example"
	}

	t := "1"
	return fmt.Sprintf("day%s.%s%s.txt", number, problemType, t)
}

func BuildProblemPathExample(number string, exampleNumber int) string {
	return fmt.Sprintf("day%s.example%s.txt", number, exampleNumber)
}

func Mod(a, b int) int {
	res := a % b
	if res < 0 {
		res += b
	}
	return res
}
