package problem5

import (
	"aoc/tools"
	"fmt"
	"strings"
)

type Problem5 struct{}

type Function int

const (
	Append Function = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Operation struct {
	op     Function
	value  int
	value2 int
}

func (op Operation) Operate(v int) int {
	switch op.op {
	case Append:
		return v*10 + op.value
	case Backspace:
		return v / 10
	case Divide:
		return v / op.value
	case Multiply:
		return v * op.value
	case Octal:
		newv := 0
		for mod := 1; v > 0; mod *= 10 {
			newv = newv + tools.Mod(v, 8)*mod
			v = v / 8
		}
		return newv
	case Replace:
		// special case, replacing 0
		if v == 0 && op.value == 0 {
			return op.value2
		}

		newv := 0
		for mod := 1; mod <= v; mod *= 10 {
			digit := tools.Mod(v/mod, 10)
			if digit == op.value {
				digit = op.value2
			}
			newv = newv + digit*mod
		}
		return newv
	default:
		panic(fmt.Sprintf("unexpected problem5.Function: %#v", op.op))
	}
}

func (op Operation) String() string {
	switch op.op {
	case Append:
		return fmt.Sprintf("[+%d]", op.value)
	case Divide:
		return fmt.Sprintf("[/%d]", op.value)
	case Multiply:
		return fmt.Sprintf("[*%d]", op.value)
	case Backspace:
		return fmt.Sprintf("[bksp]")
	case Octal:
		return fmt.Sprintf("[oct]")
	case Replace:
		return fmt.Sprintf("[%d->%d]", op.value, op.value2)
	default:
		panic(fmt.Sprintf("unexpected problem5.Function: %#v", op.op))
	}
}

func charToi(b byte) int {
	return int(b - '0')
}

func parseDay(input string) []Operation {
	ops := tools.Map(strings.Split(input, "]"), func(item string) string { return strings.Trim(item, " ")[1:] })

	operations := make([]Operation, len(ops)-1)
	for i, o := range ops {
		if len(o) < 1 {
			continue
		}

		switch o[0] {
		case '*':
			v := charToi(o[1])
			operations[i] = Operation{op: Multiply, value: v, value2: 0}
		case '/':
			v := charToi(o[1])
			operations[i] = Operation{op: Divide, value: v, value2: 0}
		case 'o':
			operations[i] = Operation{op: Octal, value: 0, value2: 0}
		case 'b':
			operations[i] = Operation{op: Backspace, value: 0, value2: 0}
		case '\n':
			continue
		default:
			if len(o) == 1 {
				v := charToi(o[0])
				operations[i] = Operation{op: Append, value: v, value2: 0}
			} else {
				v := charToi(o[0])
				v2 := charToi(o[3])
				operations[i] = Operation{op: Replace, value: v, value2: v2}
			}

		}
	}

	return operations
}

// One implements [tools.Solution].
func (p Problem5) One(input string) string {
	operations := parseDay(input)
	fmt.Println(operations)

	var data = map[int]struct{}{0: struct{}{}}
	for i := 0; i < 3; i++ {
		var newvs []int
		for _, op := range operations {
			for v, _ := range data {
				newvs = append(newvs, op.Operate(v))
			}
		}

		for _, v := range newvs {
			data[v] = struct{}{}
		}
	}

	sum := 0
	for v, _ := range data {
		sum += v
	}

	return fmt.Sprintf("%d", sum)
}

// Two implements [tools.Solution].
func (p Problem5) Two(input string) string {
	operations := parseDay(input)
	fmt.Println(operations)

	var data = map[int]struct{}{0: struct{}{}}
	for {
		var newvs []int
		for _, op := range operations {
			for v, _ := range data {
				newv := op.Operate(v)
				_, containsKey := data[newv]
				if newv < 10000 && !containsKey {
					newvs = append(newvs, newv)
				}
			}
		}

		if len(newvs) == 0 {
			break
		}

		for _, v := range newvs {
			data[v] = struct{}{}
		}
	}

	sum := 0
	for v, _ := range data {
		sum += v
	}

	return fmt.Sprintf("%d", sum)
}
