package nixie

import (
	"github.com/fluxergo/fluxergo/bot"
)

type Client struct {
	bot.Client
	Commands map[string]Command
}
