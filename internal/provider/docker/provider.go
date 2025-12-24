package docker

import (
	"context"
	"os"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
	"github.com/rs/zerolog/log"
)

type Provider struct {
	dockerClient *client.Client
	Events       chan ProviderEvent
	// container id of environment
	containerID string
	// map of network names associated to the current container
	networkNames map[string]bool
}

func NewProvider(apiClient *client.Client) *Provider {
	// hostname should be equivalent to the docker container id
	hostname, err := os.Hostname()
	if err != nil {
		log.Fatal().Err(err).Msg("could not determine hostname")

	}

	selfInspectResult, err := apiClient.ContainerInspect(context.Background(), hostname, client.ContainerInspectOptions{})
	if err != nil {
		log.Fatal().Err(err).Msg("Could not inspect the container environment")
	}

	networks := selfInspectResult.Container.NetworkSettings.Networks

	networkNames := make(map[string]bool, len(networks))

	for networkName := range networks {
		networkNames[networkName] = true
	}

	return &Provider{
		Events:       make(chan ProviderEvent),
		dockerClient: apiClient,
		containerID:  hostname,
		networkNames: networkNames,
	}
}

func (p *Provider) HandleDockerEvent(m events.Message) error {
	if m.Type != events.ContainerEventType {
		// we don't want to handle other events than container events
		return nil
	}

	if m.Action != events.ActionStart && m.Action != events.ActionDie {
		// we just want to handle started containers and when one died
		return nil
	}

	inspectRes, err := p.dockerClient.ContainerInspect(context.Background(), m.Actor.ID, client.ContainerInspectOptions{})
	if err != nil {
		return err
	}

	providerEvent, err := BuildProviderEvent(m, inspectRes, &p.networkNames)
	if err != nil {
		return err
	}

	p.Events <- providerEvent
	return nil
}

func (p *Provider) HandleDockerEventsError(err error) {
	log.Err(err).Msg("Received error in event stream")
	panic(err)
}
