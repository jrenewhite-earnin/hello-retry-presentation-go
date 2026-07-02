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
