package main

import (
	"github.com/google/uuid"
	"github.com/michielnijenhuis/cli"
)

var UUIDCmd = &cli.Command{
	Name:        "uuid",
	Description: "Generate a new UUID",
	Run: func(args []string, ctx *cli.CommandCtx) {
		ctx.IO.Write(uuid.NewString())
	},
}
