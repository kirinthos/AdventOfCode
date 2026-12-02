package main

import "context"
import "fmt"
import "flag"
import "os"

import "github.com/google/subcommands"

type Solution interface {
	One(string) string
	Two(string) string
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
