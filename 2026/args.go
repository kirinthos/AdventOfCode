package main

import (
	"aoc/tools"

	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"
)

type Problem struct {
	example       bool
	exampleNumber int
	two           bool
}

func (*Problem) Name() string     { return "problem" }
func (*Problem) Synopsis() string { return "The Advent of Code problem to execute" }
func (*Problem) Usage() string {
	return `problem [-example] [-example-number N] [number]:
	Execute the problem number's code, pass -example to execute the example input and -two to execute problem 2.

	Choose either -example or -example-number N, not both
`
}

func (p *Problem) SetFlags(f *flag.FlagSet) {
	f.BoolVar(&p.example, "example", false, "run on example input")
	f.IntVar(&p.exampleNumber, "example-number", 0, "run on example input number N")
	f.BoolVar(&p.two, "two", false, "run on day 2 solution")
}

func (p *Problem) Execute(_ context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	if len(f.Args()) < 1 {
		fmt.Println("Problem number is a required argument for this command.")
		return subcommands.ExitFailure
	}

	problemNumber := f.Args()[0]

	path := tools.BuildProblemPath(problemNumber, p.example) // if other inputs are required adjust this value/function
	if p.exampleNumber != 0 {
		path = tools.BuildProblemPathExample(problemNumber, p.exampleNumber)
	}

	fmt.Printf("Loading Problem %s at path %s\n", problemNumber, path)

	data, err := os.ReadFile(fmt.Sprintf("./inputs/%s", path))
	if err != nil {
		fmt.Println("%v", err)
		panic("Error reading file")
	}
	input := string(data)

	var result string = ""

	if constructor, ok := TypeRegistry[problemNumber]; ok {
		problem := constructor()
		if p.two {
			result = problem.Two(input)
		} else {
			result = problem.One(input)
		}
	} else {
		fmt.Println("Error: Problem Number not registered in Type Dictionary")
		return subcommands.ExitFailure
	}

	fmt.Printf("Result: %s\n", result)

	return subcommands.ExitSuccess
}
