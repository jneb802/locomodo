package main

import (
	"os"

	"github.com/benjmarston/locomodo/cmd/locomodo/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
}
