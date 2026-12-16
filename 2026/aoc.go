package main

import (
	"aoc/problem1"
	"aoc/problem2"
	"aoc/problem3"
	"aoc/problem4"
	"aoc/problem5"
	"aoc/problem6"
	"aoc/problem7"
	"aoc/tools"

	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"
)

var TypeRegistry = map[string]func() tools.Solution{
	"1": func() tools.Solution { return &problem1.Problem1{} },
	"2": func() tools.Solution { return &problem2.Problem2{} },
	"3": func() tools.Solution { return &problem3.Problem3{} },
	"4": func() tools.Solution { return &problem4.Problem4{} },
	"5": func() tools.Solution { return &problem5.Problem5{} },
	"6": func() tools.Solution { return &problem6.Problem6{} },
	"7": func() tools.Solution { return &problem7.Problem7{} },
}

func main() {
	subcommands.Register(subcommands.HelpCommand(), "")
	subcommands.Register(subcommands.FlagsCommand(), "")
	subcommands.Register(subcommands.CommandsCommand(), "")
	subcommands.Register(&Problem{}, "")

	flag.Parse()
	ctx := context.Background()

	os.Exit(int(subcommands.Execute(ctx)))

	fmt.Println("Hello, World!")
}
