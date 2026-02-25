package nixie

import (
	"log/slog"

	"github.com/fluxergo/fluxergo/events"
	"github.com/fluxergo/fluxergo/fluxer"
)

type Message struct {
	*events.MessageCreate

	Client *Client
}

func (msg *Message) Send(content string, embed ...fluxer.Embed) {
	if _, err := msg.Client.Rest.CreateMessage(msg.ChannelID, fluxer.NewMessageCreate().WithContent(content).WithEmbeds(embed...)); err != nil {
		slog.Error("error while sending message", slog.Any("err", err))
		return
	}

	return
}

func (msg *Message) Reply(content string, embed ...fluxer.Embed) {
	if _, err := msg.Client.Rest.CreateMessage(msg.ChannelID, fluxer.NewMessageCreate().WithContent(content).WithEmbeds(embed...).WithMessageReferenceByID(msg.MessageID)); err != nil {
		slog.Error("error while sending message", slog.Any("err", err))
		return
	}

	return
}
