package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var WordCountCmd = &cli.Command{
	Name:        "word-count",
	Description: "Calculate the word count for the input string",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "Input string to calculate word count for",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		wordCount := len(strings.Fields(input))
		ctx.IO.Writelnf("%d", wordCount)
	},
}
