package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var SubstrCountCmd = &cli.Command{
	Name:        "substr-count",
	Description: "Count the number of occurrences of a substring in the input string",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "offset",
			Description: "The offset to start counting from",
			Value:       "0",
			Validator:   cli.IsPositiveOrZeroInt,
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to search in",
			Required:    true,
		},
		&cli.StringArg{
			Name:        "substring",
			Description: "The substring to count",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		substring := ctx.IO.String("substring")
		offset := ctx.IO.Int("offset")

		count := 0
		if offset < len(input) {
			count = strings.Count(input[offset:], substring)
		}

		ctx.IO.Writef("%d", count)
	},
}
