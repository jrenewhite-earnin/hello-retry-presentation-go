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
