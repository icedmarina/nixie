package main

import (
	"context"
	_ "embed"
	"log/slog"
	"os"
	"os/signal"
	"path"
	"plugin"
	"strings"
	"syscall"

	"github.com/fluxergo/fluxergo"
	"github.com/fluxergo/fluxergo/bot"
	"github.com/fluxergo/fluxergo/events"
	"github.com/icedmarina/nixie/nixie"
)

var (
	client nixie.Client
	token  = os.Getenv("fluxergo_token")
	prefix = "-"
)

func main() {
	logger := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	slog.SetDefault(slog.New(logger))
	slog.Info("Starting Nixie")

	flux, err := fluxergo.New(token,
		bot.WithDefaultGateway(),
		bot.WithEventListenerFunc(onMessage),
	)

	client = nixie.Client{
		Client: *flux,
	}

	if err != nil {
		slog.Error("error while building bot instance", slog.Any("err", err))
		return
	}

	files, err := os.ReadDir("build/plugins")

	if err != nil {
		panic(err)
	}

	for _, file := range files {
		p, err := plugin.Open(path.Join("build/plugins", file.Name()))

		if err != nil {
			slog.Error("error while opening plugin", slog.Any("err", err))
			continue
		}

		symbol, err := p.Lookup("Plugin")

		if err != nil {
			slog.Error("plugin symbol not found")
			continue
		}

		plug, ok := symbol.(func() nixie.Command)

		if !ok {
			slog.Error("plugin symbol is not a func() nixie.Command", slog.Any("symbol", symbol))
			continue
		}

		name := strings.Split(path.Base(file.Name()), ".")[0]
		client.Commands[name] = plug()
	}

	if err = client.OpenGateway(context.TODO()); err != nil {
		slog.Error("error while connecting to fluxer", slog.Any("err", err))
		os.Exit(1)
	}

	defer client.Close(context.TODO())

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
}

// will move to a different function later
func onMessage(e *events.MessageCreate) {
	event := nixie.Message{
		Client:        &client,
		MessageCreate: e,
	}

	parts := strings.Split(e.Message.Content, " ")

	if strings.HasPrefix(parts[0], prefix) {
		parts[0] = strings.TrimPrefix(parts[0], prefix)

		value, ok := client.Commands[parts[0]]
		if !ok {
			return
		}

		slog.Debug("executing command", slog.Any("command", parts[0]), slog.Any("args", parts[1:]))
		ok = value.Execute(&event)

		if !ok {
			event.Send("Failed to execute command. Please try again later or contact the developer.")
			return
		}
	}
}
