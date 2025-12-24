package main

import (
	"context"
	"os"

	"github.com/kiesman99/docker-event-watcher/internal/provider/docker"
	"github.com/moby/moby/api/types/events"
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

	filters := make(client.Filters)
	filters.Add("event", string(events.ActionStart), string(events.ActionDie))
	filters.Add("type", string(events.ContainerEventType))

	eventResult := apiClient.Events(context.Background(), client.EventsListOptions{
		Filters: filters,
	})

	go func() {
		log.Info().Msg("listening for docker events...")
		for {
			select {
			case msg := <-eventResult.Messages:
				provider.HandleDockerEvent(msg)
			case err := <-eventResult.Err:
				provider.HandleDockerEventsError(err)
			}
		}
	}()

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
}

func isRunningInContainer() bool {
	if _, err := os.Stat("/dockerenv"); err != nil {
		return false
	}

	return true
}
