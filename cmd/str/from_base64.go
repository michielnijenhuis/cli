package main

import (
	"encoding/base64"

	"github.com/michielnijenhuis/cli"
)

var FromBase64Cmd = &cli.Command{
	Name:        "from-base64",
	Description: "Decode the input string from Base64",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to decode",
			Required:    true,
		},
	},
	RunE: func(args []string, ctx *cli.CommandCtx) error {
		input := ctx.IO.String("input")

		decoded, err := base64.StdEncoding.DecodeString(input)
		if err != nil {
			return err
		}

		ctx.IO.Write(string(decoded))
		return nil
	},
}
