package main

import (
	"encoding/base64"
	"math/rand"
	"strings"

	"github.com/michielnijenhuis/cli"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var RandomCmd = &cli.Command{
	Name:        "random",
	Description: "Generate a random string",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "length",
			Shortcuts:   []string{"l"},
			Description: "The length of the random string to generate",
			Value:       "16",
			Validator:   cli.IsPositiveInt,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		length := ctx.IO.Int("length")

		var sb strings.Builder
		for i := 0; i < length; i++ {
			sb.WriteByte(charset[rand.Intn(len(charset))])
		}

		str := sb.String()
		str = base64.StdEncoding.EncodeToString([]byte(str))
		str = strings.ReplaceAll(str, "/", "")
		str = strings.ReplaceAll(str, "+", "")
		str = strings.ReplaceAll(str, "=", "")

		ctx.IO.Write(str)
	},
}
