package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/kiesman99/docker-event-watcher/internal/provider/docker"
	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

func main() {

	// if !isRunningInContainer() {
	// 	log.Fatalln("This app needs to run in a docker container. Look into the readme for more details")
	// }

	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		panic(err)
	}
	defer apiClient.Close()

	provider := docker.NewProvider(apiClient)

	filters := make(client.Filters)
	filters.Add("event", string(events.ActionStart), string(events.ActionDie))
	filters.Add("type", string(events.ContainerEventType))

	eventResult := apiClient.Events(context.Background(), client.EventsListOptions{
		Filters: filters,
	})

	go func() {
		fmt.Println("Listening for docker events...")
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

		bytes, err := json.Marshal(event)
		if err != nil {
			fmt.Println("Could not marshal event")
			return
		}

		fmt.Println(string(bytes))
	}
}

func isRunningInContainer() bool {
	if _, err := os.Stat("/dockerenv"); err != nil {
		return false
	}

	return true
}
