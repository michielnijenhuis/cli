package main

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/michielnijenhuis/cli"
)

const (
	Letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Numbers = "0123456789"
	Symbols = "~!@#$%^&*()-_=+[]{}|;:,.<>/?"
	Spaces  = " "
)

var PasswordCmd = &cli.Command{
	Name:        "password",
	Description: "Generates a secure password",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "length",
			Shortcuts:   []string{"l"},
			Description: "Length of the generated password",
			Value:       "16",
			Validator:   cli.IsPositiveInt,
		},
		&cli.BoolFlag{
			Name:        "letters",
			Description: "Whether or not to include letters",
			Value:       true,
			Negatable:   true,
		},
		&cli.BoolFlag{
			Name:        "numbers",
			Description: "Whether or not to include numbers",
			Value:       true,
			Negatable:   true,
		},
		&cli.BoolFlag{
			Name:        "symbols",
			Description: "Whether or not to include symbols",
			Value:       true,
			Negatable:   true,
		},
		&cli.BoolFlag{
			Name:        "spaces",
			Description: "Whether or not to include spaces",
			Value:       false,
			Negatable:   true,
		},
	},
	RunE: func(args []string, ctx *cli.CommandCtx) error {
		length := ctx.IO.Int("length")
		letters := ctx.IO.Bool("letters")
		numbers := ctx.IO.Bool("numbers")
		symbols := ctx.IO.Bool("symbols")
		spaces := ctx.IO.Bool("spaces")

		if !letters && !numbers && !symbols && !spaces {
			return fmt.Errorf("At least one character pool must be enabled.")
		}

		charPool := ""
		if letters {
			charPool += Letters
		}
		if numbers {
			charPool += Numbers
		}
		if symbols {
			charPool += Symbols
		}
		if spaces {
			charPool += Spaces
		}

		chars := strings.Split(charPool, "")
		rand.Shuffle(len(chars), func(i, j int) { chars[i], chars[j] = chars[j], chars[i] })

		password := ""
		for i := 0; i < length; i++ {
			password += getChar(charPool)
		}

		passwordChars := strings.Split(password, "")
		rand.Shuffle(len(passwordChars), func(i, j int) { passwordChars[i], passwordChars[j] = passwordChars[j], passwordChars[i] })
		password = strings.Join(passwordChars, "")

		ctx.IO.Write(password)

		return nil
	},
}

func getChar(source string) string {
	return string(source[rand.Intn(len(source))])
}
