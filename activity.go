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
