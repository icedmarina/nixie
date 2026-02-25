package cmd

import (
	"github.com/icedmarina/nixie/nixie"
)

func Execute(e *nixie.Message) bool {
	e.Reply("pong2")
	return true
}
