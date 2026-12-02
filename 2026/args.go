package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"
)

type Problem struct {
	test bool
	two  bool
}

func (*Problem) Name() string     { return "problem" }
func (*Problem) Synopsis() string { return "The Advent of Code problem to execute" }
func (*Problem) Usage() string {
	return `problem [-test] [number]:
	Execute the problem number's code, pass -test to execute the sample input and -two to execute problem 2.
`
}

func (p *Problem) SetFlags(f *flag.FlagSet) {
	f.BoolVar(&p.test, "test", false, "run on sample input")
	f.BoolVar(&p.two, "two", false, "run on day 2 solution")
}

func (p *Problem) Execute(_ context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	if len(f.Args()) < 1 {
		fmt.Println("Problem number is a required argument for this command.")
		return subcommands.ExitFailure
	}

	problemNumber := f.Args()[0]
	path := BuildProblemPath(problemNumber, p.test, false) // if other inputs are required adjust this value/function

	fmt.Printf("Loading Problem %s at path %s\n", problemNumber, path)

	data, err := os.ReadFile(fmt.Sprintf("./inputs/%s", path))
	if err != nil {
		fmt.Println("%v", err)
		panic("Error reading file")
	}
	input := string(data)

	var result string = ""

	switch problemNumber {
	case "1":
		{
			problem := Problem1{}
			if p.two {
				result = problem.Two(input)
			} else {
				result = problem.One(input)
			}

		}
	case "2":
		{
			problem := Problem2{}
			if p.two {
				result = problem.Two(input)
			} else {
				result = problem.One(input)
			}

		}

	default:
		fmt.Println("Invalid Problem Number")

	}

	fmt.Printf("Result: %s\n", result)

	return subcommands.ExitSuccess
}
