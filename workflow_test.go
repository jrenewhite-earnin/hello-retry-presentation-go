package app

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

func TestWelcomeWorkflowSuccess(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestWorkflowEnvironment()
	env.RegisterActivity(&Activities{})

	input := WelcomeInput{
		Name:                     "Temporal",
		SimulateTransientFailure: false,
	}

	parts := GreetingParts{
		Prefix: "Hello",
		Name:   "Temporal",
	}

	env.OnActivity("ComposeGreeting", mock.Anything, input).Return(parts, nil)
	env.OnActivity("BuildMessage", mock.Anything, parts).Return("Hello, Temporal! Temporal retried safely and completed the workflow.", nil)

	env.ExecuteWorkflow(WelcomeWorkflow, input)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result string
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, "Hello, Temporal! Temporal retried safely and completed the workflow.", result)
}

func TestWelcomeWorkflowStopsAfterActivityError(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestWorkflowEnvironment()
	env.RegisterActivity(&Activities{})

	input := WelcomeInput{
		Name:                     "Demo",
		SimulateTransientFailure: true,
	}

	env.OnActivity("ComposeGreeting", mock.Anything, input).Return(GreetingParts{}, errors.New("temporary greeting service outage"))

	env.ExecuteWorkflow(WelcomeWorkflow, input)

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError())
}
