package main

import (
	"github.com/icedmarina/nixie/nixie"
	"github.com/icedmarina/nixie/plugins/ping/cmd"
)

// Plugin : NOT UNUSED !! It is dynamically imported for hot reloading and live command patching.
func Plugin() nixie.Command {
	return nixie.Command{
		Name:        "ping",
		Description: "Ping pong",
		Usage:       "ping",
		Execute:     cmd.Execute,
	}
}
