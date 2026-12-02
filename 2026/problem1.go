package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Problem1 struct{}

func parseDay1(input string) []int {
	lines := strings.Split(input, "\n")
	return Map(lines[:len(lines)-1], func(v string) int {
		num, err := strconv.Atoi(v)
		if err != nil {
			fmt.Printf("\nValue: %s\nError: %v\n", v, err)
		}
		return num
	})
}

func findNLargest(m map[int]int, n int) []int {
	l := make([]struct {
		value int
		count int
	}, n)

	var toMove = -1

	for k, v := range m {
		toMove = -1

		for i, s := range l {
			if v < s.count {
				break
			}
			toMove = i
		}

		if toMove > -1 {
			copy(l[0:], l[1:toMove+1])
			l[toMove].value = k
			l[toMove].count = v
		}
	}

	return Map(l, func(v struct {
		value int
		count int
	}) int {
		return v.value
	})
}

func findNSmallest(m map[int]int, n int) []int {
	l := make([]struct {
		value int
		count int
	}, n)

	var toMove = -1

	for k, v := range m {
		toMove = 0

		for toMove < n && l[toMove].count > 0 && v > l[toMove].count {
			toMove++
		}

		if toMove < n {
			copy(l[toMove+1:], l[toMove:])
			l[toMove].value = k
			l[toMove].count = v
		}
	}

	return Map(l, func(v struct {
		value int
		count int
	}) int {
		return v.value
	})
}

// One implements [Solution].
func (p Problem1) One(input string) string {
	numbers := parseDay1(input)
	m := make(map[int]int, 1000)

	for _, v := range numbers {
		m[v] = m[v] + 1
	}

	nLargest := findNLargest(m, 3)
	fmt.Println(nLargest)
	product := 1
	for _, v := range nLargest {
		product *= v
	}

	return fmt.Sprintf("%d", product)
}

// Two implements [Solution].
func (p Problem1) Two(input string) string {
	numbers := parseDay1(input)
	m := make(map[int]int, 1000)

	for _, v := range numbers {
		m[v] = m[v] + 1
	}

	nSmallest := findNSmallest(m, 3)
	fmt.Println(nSmallest)
	product := 1
	for _, v := range nSmallest {
		product *= v
	}

	return fmt.Sprintf("%d", product)
}

var problem1 Solution = Problem1{}
