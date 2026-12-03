package main

import (
	"regexp"
	"strings"

	"github.com/michielnijenhuis/cli"
)

var squishRe = regexp.MustCompile(`(\s|\x{3164}|\x{1160})+`)

var SquishCmd = &cli.Command{
	Name:        "squish",
	Description: "Remove all 'extra' blank space from the given string",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to squish",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		output := strings.TrimSpace(input)
		output = squishRe.ReplaceAllString(output, " ")

		ctx.IO.Write(output)
	},
}
