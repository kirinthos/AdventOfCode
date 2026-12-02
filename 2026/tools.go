package main

import "fmt"

func Map[T any, U any](l []T, f func(T) U) []U {
	r := make([]U, len(l))
	for i, v := range l {
		r[i] = f(v)
	}
	return r
}

func BuildProblemPath(number string, test bool, two bool) string {
	problemType := "input"
	if test {
		problemType = "sample"
	}

	t := "1"
	if two {
		t = "2"
	}
	return fmt.Sprintf("day%s.%s%s", number, problemType, t)
}

func mod(a, b int) int {
	res := a % b
	if res < 0 {
		res += b
	}
	return res
}
