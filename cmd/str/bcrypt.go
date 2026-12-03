package main

import (
	"github.com/michielnijenhuis/cli"
	"golang.org/x/crypto/bcrypt"
)

var BcryptCmd = &cli.Command{
	Name:        "bcrypt",
	Description: "Compute the bcrypt hash of the input string",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "cost",
			Description: "Cost of the bcrypt hashing",
			Value:       "10",
			Validator:   cli.IsPositiveInt,
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "Input string to hash",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		cost := ctx.IO.Int("cost")

		hash, err := bcrypt.GenerateFromPassword([]byte(input), cost)
		if err != nil {
			ctx.IO.Error(err.Error())
			return
		}

		ctx.IO.Write(string(hash))
	},
}
