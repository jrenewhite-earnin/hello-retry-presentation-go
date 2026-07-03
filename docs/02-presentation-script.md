# Presentation Script

## Short story

This demo shows the four main pieces of a Temporal application:

1. A Workflow that defines the durable orchestration.
2. Activities that do the real work.
3. A Worker that hosts the Workflow and Activities.
4. A client that starts the Workflow.

## Suggested live flow

### Step 1: Show the project shape

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
find . -maxdepth 2 -type f | sort
```

Talking points:

- `workflow.go` contains durable orchestration.
- `activity.go` contains the code that can safely fail and retry.
- `worker/main.go` runs the Worker.
- `client/main.go` starts a Workflow Execution.
- `workflow_test.go` tests the orchestration without needing a live Temporal Service.

### Step 2: Show the Workflow first

Talking points:

- The Workflow is where we define the business flow.
- We configure `ActivityOptions` and a `RetryPolicy`.
- The Workflow itself does not handle transient retry logic manually.
- Temporal stores event history and can continue safely after failures.

### Step 3: Show the Activities

Talking points:

- Activities are where non-deterministic work belongs.
- In this demo, `ComposeGreeting` intentionally fails on attempt 1 when `--retry-demo` is used.
- The retry is driven by Temporal, not by a custom loop in application code.

### Step 4: Connect to Temporal Cloud and run the happy path

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
go run worker/main.go
```

In a new terminal:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
go run client/main.go Jose
```

Talking points:

- The Worker picks up tasks from the task queue.
- The client waits for the result and prints it.
- We are pointing the same code at Temporal Cloud, not a local dev server.

### Step 5: Run the retry path

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
go run client/main.go --retry-demo Jose
```

Talking points:

- The first Activity attempt fails.
- Temporal records the failure and retries automatically.
- The Workflow still finishes successfully.
- This is the main value proposition: durable execution without hand-written retry orchestration.

### Step 6: Open Temporal Cloud

Talking points:

- Show the workflow timeline.
- Show failed and retried Activity attempts.
- Show the event history.
- Point out that the Workflow logic stayed simple.
- Mention that local dev is still possible, but Cloud is the intended presentation path.

## Backup explanation if someone asks about determinism

Use this short answer:

> Workflow code must be deterministic because Temporal can replay it from event history. Operations that can vary, fail, or depend on the outside world should live in Activities.
