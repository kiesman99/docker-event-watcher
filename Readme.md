# docker event watcher

> This project is not yet finished

This project contains a self-crafted version on how a docker event watcher could look like. An event watcher like this could be used for a reverse proxy to automagically configure new proxy endpoints. It uses the moby client to watch for events that are published by the running docker engine, processes these events, filters useful information and creates a log entry witht he information. All information gathered should be sufficient to configure a simple reverse proxy (that does not deal with various edge cases).

## Usage

This implementation heavily relies on docker. I cannot garuantee this version will work with other container engines. The watcher *needs to run in a docker container* because it uses the DNS that is created by docker when 1..n containers are using the same network. Say you have the watcher and _whoami01_ and _whoami02_ containers running, all connected via the same network. Then the watcher (or in the real world the reverse proxy) will be able to resolve an ip to _whoami02_ and _whoami02_ by using the container names as domain name. Look at the _compose.dev.yaml_ for an example how to set up this watcher.

## Labels

Labels are used to configure the proxy. The following labels are supported:

| Label    | Type                                      | Description                                                                                                                |
| -------- | ----------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| prefix   | string                                    | The prefix that is defined in the proxy                                                                                    |
| timeout  | string (time parseable like 5m, 5m2s, 1h) | The timeout that is set up when talking to the upstream.                                                                   |
| upstream | string                                    | upstream that should be used by the proxy. Normally you do not need to configure this value as it get's calculated for you |

### Usage

```compose.yaml
services:
  watcher:
    build: .
    volumes:
      - .:/app
      - /var/run/docker.sock:/var/run/docker.sock
    networks:
      - proxy
    command: sh -c "go run ./cmd/main.go"

  whoami01:
    image: "traefik/whoami"
    depends_on:
      - watcher
    networks:
      - proxy
    labels:
      - "prefix=/api/one"

  whoami02:
    image: "traefik/whoami"
    depends_on:
      - watcher
    networks:
      - proxy
    labels:
      - "prefix=/api/two"
      - "timeout=5m"

networks:
  proxy:
    name: proxy
```

You can see _whoami01_ configured with the prefix _/api/one_ and no timeout so the default will be selected and _whoami02_ with the prefix _/api/two_ and an explicit timeout of five minutes (5m).

## Logged Information

| Field       | Description                                                                  | Usage                                                           | Default |
| ----------- | ---------------------------------------------------------------------------- | --------------------------------------------------------------- | ------- |
| Type        | The type of event this log is associated to                                  | Used to determine wether to configure or de-configure the proxy | /       |
| ID          | The id of the docker container of the processed event                        | Used for tracing the docker container                           | /       |
| NetworkName | The docker network name both the watcher and the container are assocaited to | Just a log                                                      | /       |
| Prefix      | The prefix that is defined by the respected label                            | Used to configure the prefix in the reverse proxy               | /       |
| Backend     | The DNS Name of the container used in the docker network                     | Used as the upstream address in the proxy                       | /       |
| Timeout     | A timeout that is configured by the respected label                          | Used to configure the timeout in the proxy                      | 10s     |
