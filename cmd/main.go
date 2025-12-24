package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/kiesman99/docker-event-watcher/internal/provider/docker"
	"github.com/moby/moby/client"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	log.Info().Msg("This applications should run in docker")

	// if !isRunningInContainer() {
	// 	log.Fatalln("This app needs to run in a docker container. Look into the readme for more details")
	// }

	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		log.Err(err).Msg("unable to create docker api client")
		panic(err)
	}
	defer apiClient.Close()
	log.Info().Msg("created docker api client")

	provider := docker.NewProvider(apiClient)

	done := make(chan bool)

	go provider.Start(done)

	go func() {
		for {
			event := <-provider.Events

			log.Info().
				Str("type", string(event.Type)).
				Str("id", event.ID).
				Str("networkname", event.NetworkName).
				Str("prefix", event.Prefix).
				Str("backend", event.Backend).
				Str("timeout", event.Timeout).
				Send()
		}
	}()

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM, syscall.SIGINT)

	<-c
	log.Info().Msg("exit watcher")
	done <- true
}

func isRunningInContainer() bool {
	if _, err := os.Stat("/dockerenv"); err != nil {
		return false
	}

	return true
}
