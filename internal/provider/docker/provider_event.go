package docker

import (
	"fmt"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

type ProviderEventType string

const (
	ProviderEventStart ProviderEventType = "start"
	ProviderEventDie   ProviderEventType = "die"
)

type ProviderEvent struct {
	Type        ProviderEventType `json:"type"`
	ID          string            `json:"id"`
	NetworkName string            `json:"network"`
	Prefix      string            `json:"prefix"`
	Backend     string            `json:"backend"`
	Timeout     string            `json:"timeout"`
}

func BuildProviderEvent(m events.Message, inspectResult client.ContainerInspectResult, networks *map[string]bool) (ProviderEvent, error) {
	providerEventType, err := determineType(m.Action)
	if err != nil {
		return ProviderEvent{}, err
	}

	network, err := determineNetwork(networks, inspectResult.Container.NetworkSettings)
	if err != nil {
		return ProviderEvent{}, nil
	}

	return ProviderEvent{
		Type:        providerEventType,
		ID:          m.Actor.ID,
		Prefix:      determinePrefix(m.Actor.Attributes),
		Backend:     determineBackend(inspectResult),
		Timeout:     determineTimeout(m.Actor.Attributes).String(),
		NetworkName: network,
	}, nil
}

func determineType(action events.Action) (ProviderEventType, error) {
	switch action {
	case events.ActionStart:
		return ProviderEventStart, nil
	case events.ActionDie:
		return ProviderEventDie, nil
	default:
		return "", fmt.Errorf("Action type '%s' not expected", action)
	}
}

func determineBackend(inspectResult client.ContainerInspectResult) string {
	fmt.Println(inspectResult.Container.NetworkSettings.Networks)

	for _, networkConfig := range inspectResult.Container.NetworkSettings.Networks {
		// fmt.Println("@@@@@@")
		// fmt.Printf("Networkname: %s\n", networkName)
		// fmt.Printf("IP: %s\n", networkConfig.IPAddress)
		// fmt.Printf("DNS Names: %v\n", networkConfig.DNSNames)
		// fmt.Println("@@@@@@")

		if len(networkConfig.DNSNames) > 0 {
			return fmt.Sprintf("http://%s:%s", networkConfig.DNSNames[0], "80")
		}

		if networkConfig.IPAddress.IsValid() {
			return fmt.Sprintf("http://%s:%s", networkConfig.IPAddress, "80")
		}
	}

	return "ERROR"
}

func determinePrefix(attr map[string]string) string {
	if attr[string(LabelKeyPrefix)] == "" {
		return "/api/"
	}

	return attr[string(LabelKeyPrefix)]
}

const DEFAULT_TIMEOUT = 10 * time.Second

func determineTimeout(attr map[string]string) time.Duration {
	timeout := attr[string(LabelKeyTimeout)]
	if timeout != "" {
		parsed, err := time.ParseDuration(timeout)
		if err != nil {
			fmt.Printf("Could not determine timeout of value '%s', took default", timeout)
			return DEFAULT_TIMEOUT
		}

		return parsed
	}

	return DEFAULT_TIMEOUT
}

func determineNetwork(hostNetworks *map[string]bool, containerNetworkSettings *container.NetworkSettings) (string, error) {
	for hostNetworkname := range *hostNetworks {
		if hostNetworkname == "" {
			continue
		}

		if _, isPresent := containerNetworkSettings.Networks[hostNetworkname]; isPresent {
			return hostNetworkname, nil
		}
	}

	return "", fmt.Errorf("could not find overlapping network")
}
