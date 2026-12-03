package main

import (
	"encoding/base64"

	"github.com/michielnijenhuis/cli"
)

var ToBase64Cmd = &cli.Command{
	Name:        "to-base64",
	Description: "Encode the input string to Base64",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to encode",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")

		encoded := base64.StdEncoding.EncodeToString([]byte(input))
		ctx.IO.Write(encoded)
	},
}
