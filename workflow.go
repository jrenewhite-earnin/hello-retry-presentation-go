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
