package app

import (
	"crypto/tls"
	"fmt"
	"os"
	"strings"

	"go.temporal.io/sdk/client"
)

const GreetingTaskQueueName = "HELLO_PRESENTATION_TASK_QUEUE"

type WelcomeInput struct {
	Name                     string
	SimulateTransientFailure bool
}

type GreetingParts struct {
	Prefix string
	Name   string
}

// CreateClientOptionsFromEnv reads direct environment variables for optional remote connectivity.
func CreateClientOptionsFromEnv() (client.Options, error) {
	options := client.Options{}

	if address := os.Getenv("TEMPORAL_ADDRESS"); address != "" {
		options.HostPort = address
	}
	if namespace := os.Getenv("TEMPORAL_NAMESPACE"); namespace != "" {
		options.Namespace = namespace
	}
	if apiKey := os.Getenv("TEMPORAL_API_KEY"); apiKey != "" {
		options.Credentials = client.NewAPIKeyStaticCredentials(apiKey)
		options.ConnectionOptions.TLS = &tls.Config{}
	}

	if strings.Contains(options.HostPort, ".tmprl.cloud:") && options.ConnectionOptions.TLS == nil {
		options.ConnectionOptions.TLS = &tls.Config{}
	}

	if options.HostPort == "" && options.Namespace != "" {
		return client.Options{}, fmt.Errorf("TEMPORAL_NAMESPACE was set without TEMPORAL_ADDRESS")
	}

	return options, nil
}
