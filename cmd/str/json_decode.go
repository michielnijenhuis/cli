package main

import (
	"encoding/json"

	"github.com/TylerBrock/colorjson"
	"github.com/fatih/color"
	"github.com/michielnijenhuis/cli"
)

var JsonDecodeCmd = &cli.Command{
	Name:        "json-decode",
	Aliases:     []string{"json"},
	Description: "Decodes a JSON string",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "indent",
			Shortcuts:   []string{"i"},
			Description: "The number of spaces to use for indentation",
			Value:       "4",
			Validator:   cli.IsPositiveInt,
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The JSON string to decode",
			Required:    true,
		},
	},
	RunE: func(args []string, ctx *cli.CommandCtx) error {
		input := ctx.IO.String("input")
		var value any
		err := json.Unmarshal([]byte(input), &value)
		if err != nil {
			return err
		}

		f := colorjson.NewFormatter()
		f.BoolColor = color.New(color.FgBlue)
		f.StringColor = color.RGB(206, 145, 120)
		f.NumberColor = color.RGB(148, 212, 154)
		f.KeyColor = color.RGB(156, 220, 254)
		f.NullColor = color.New(color.FgBlue)

		indent := ctx.IO.Int("indent")
		f.Indent = indent

		prettyJson, _ := f.Marshal(value)
		ctx.IO.Writeln(string(prettyJson))

		return nil
	},
}
