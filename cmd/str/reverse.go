package main

import (
	"github.com/michielnijenhuis/cli"
)

var ReverseCmd = &cli.Command{
	Name:        "reverse",
	Description: "Reverse the input string",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "Input string to reverse",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")

		chars := make([]byte, 0, len(input))
		for i := len(input) - 1; i >= 0; i-- {
			chars = append(chars, input[i])
		}

		ctx.IO.Write(string(chars))
	},
}
