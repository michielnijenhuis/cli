package main

import (
	"github.com/michielnijenhuis/cli"
)

var TruncateCmd = &cli.Command{
	Name:        "truncate",
	Description: "Truncate a string to a specified length",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The string to truncate",
			Required:    true,
		},
		&cli.StringArg{
			Name:        "length",
			Description: "The length to truncate the string to",
			Validator:   cli.IsPositiveInt,
			Value:       "100",
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		length := ctx.IO.Int("length")
		ellipsis := "..."
		ellipsisLen := len(ellipsis)

		if len(input) > length {
			input = input[:length-ellipsisLen] + ellipsis
		}

		ctx.IO.Write(input)
	},
}
