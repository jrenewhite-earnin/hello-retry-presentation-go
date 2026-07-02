# Copy/Paste Code

This file mirrors the working project so you can paste code live if needed.

## `go.mod`

```go
module hello-retry-presentation-go

go 1.24.0

require (
	github.com/stretchr/testify v1.10.0
	go.temporal.io/sdk v1.37.0
)
```

## `shared.go`

```go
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
```

## `workflow.go`

```go
package app

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func WelcomeWorkflow(ctx workflow.Context, input WelcomeInput) (string, error) {
	logger := workflow.GetLogger(ctx)

	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:    time.Second,
		BackoffCoefficient: 2.0,
		MaximumInterval:    5 * time.Second,
		MaximumAttempts:    3,
	}

	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy:         retryPolicy,
	}

	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	logger.Info("welcome workflow started", "name", input.Name, "simulateTransientFailure", input.SimulateTransientFailure)

	var parts GreetingParts
	if err := workflow.ExecuteActivity(ctx, "ComposeGreeting", input).Get(ctx, &parts); err != nil {
		return "", err
	}

	var message string
	if err := workflow.ExecuteActivity(ctx, "BuildMessage", parts).Get(ctx, &message); err != nil {
		return "", err
	}

	logger.Info("welcome workflow completed", "message", message)
	return message, nil
}
```

## `activity.go`

```go
package app

import (
	"context"
	"errors"
	"fmt"

	"go.temporal.io/sdk/activity"
)

type Activities struct{}

func (a *Activities) ComposeGreeting(ctx context.Context, input WelcomeInput) (GreetingParts, error) {
	logger := activity.GetLogger(ctx)
	info := activity.GetInfo(ctx)

	logger.Info("compose greeting activity started", "attempt", info.Attempt, "name", input.Name)

	if input.SimulateTransientFailure && info.Attempt == 1 {
		logger.Warn("simulating transient failure on first activity attempt")
		return GreetingParts{}, errors.New("temporary greeting service outage")
	}

	return GreetingParts{
		Prefix: "Hello",
		Name:   input.Name,
	}, nil
}

func (a *Activities) BuildMessage(ctx context.Context, parts GreetingParts) (string, error) {
	logger := activity.GetLogger(ctx)
	message := fmt.Sprintf("%s, %s! Temporal retried safely and completed the workflow.", parts.Prefix, parts.Name)
	logger.Info("build message activity completed", "message", message)
	return message, nil
}
```

## `worker/main.go`

```go
package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	app "hello-retry-presentation-go"
)

func main() {
	clientOptions, err := app.CreateClientOptionsFromEnv()
	if err != nil {
		log.Fatalln("failed to create client options:", err)
	}

	c, err := client.Dial(clientOptions)
	if err != nil {
		log.Fatalln("unable to create Temporal client:", err)
	}
	defer c.Close()

	w := worker.New(c, app.GreetingTaskQueueName, worker.Options{})

	w.RegisterWorkflow(app.WelcomeWorkflow)
	w.RegisterActivity(&app.Activities{})

	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalln("unable to start worker:", err)
	}
}
```

## `client/main.go`

```go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"go.temporal.io/sdk/client"

	app "hello-retry-presentation-go"
)

func main() {
	retryDemo := flag.Bool("retry-demo", false, "simulate a transient failure on the first activity attempt")
	flag.Parse()

	name := "Temporal"
	if flag.NArg() > 0 {
		name = flag.Arg(0)
	}

	clientOptions, err := app.CreateClientOptionsFromEnv()
	if err != nil {
		log.Fatalln("failed to create client options:", err)
	}

	c, err := client.Dial(clientOptions)
	if err != nil {
		log.Fatalln("unable to create Temporal client:", err)
	}
	defer c.Close()

	input := app.WelcomeInput{
		Name:                     name,
		SimulateTransientFailure: *retryDemo,
	}

	options := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("hello-demo-%d", time.Now().UnixNano()),
		TaskQueue: app.GreetingTaskQueueName,
	}

	we, err := c.ExecuteWorkflow(context.Background(), options, app.WelcomeWorkflow, input)
	if err != nil {
		log.Fatalln("unable to start workflow:", err)
	}

	log.Printf("WorkflowID: %s RunID: %s\n", we.GetID(), we.GetRunID())

	var result string
	if err := we.Get(context.Background(), &result); err != nil {
		log.Fatalln("unable to get workflow result:", err)
	}

	log.Println(result)
}
```
