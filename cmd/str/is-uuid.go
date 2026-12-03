package main

import (
	"os"

	"github.com/google/uuid"
	"github.com/michielnijenhuis/cli"
)

var IsUUIDCmd = &cli.Command{
	Name:        "is-uuid",
	Description: "Check if the input string is a valid UUID",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:        "output",
			Shortcuts:   []string{"o"},
			Description: "Output the result of the UUID check as `true` or `false`",
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "Input string to check for UUID validity",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		output := ctx.IO.Bool("output")

		if err := uuid.Validate(input); err != nil {
			if output {
				ctx.IO.Write("false")
			}

			os.Exit(1)
		}

		if output {
			ctx.IO.Write("true")
		}
	},
}
