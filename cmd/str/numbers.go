package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var NumbersCmd = &cli.Command{
	Name:        "numbers",
	Description: "Remove all non-numeric characters from the input string",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to filter for numeric characters",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")

		var sb strings.Builder
		for _, r := range input {
			if r >= '0' && r <= '9' {
				sb.WriteRune(r)
			}
		}

		ctx.IO.Write(sb.String())
	},
}
