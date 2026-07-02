# Local Setup

This follows the current Temporal docs and Learn Temporal Go tutorial flow, but keeps the demo smaller for a presentation.

References:

- https://docs.temporal.io/
- https://learn.temporal.io/getting_started/go/hello_world_in_go/

## 1. Start the Temporal dev server

Open terminal 1:

```bash
temporal server start-dev
```

What to mention while presenting:

- This starts a local Temporal Service for development.
- The default gRPC endpoint is `localhost:7233`.
- The Web UI is available at `http://localhost:8233`.

## 2. Start the Worker

Open terminal 2:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run worker/main.go
```

What to mention:

- The Worker polls the task queue.
- It hosts both the Workflow code and the Activity implementations.

## 3. Start the Workflow

Open terminal 3:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go Jose
```

Expected result:

```text
Hello, Jose! Temporal retried safely and completed the workflow.
```

## 4. Demo retries in the UI

Run the same workflow with a simulated transient failure:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go --retry-demo Jose
```

What to show in the UI:

- Open `http://localhost:8233`
- Open the latest Workflow Execution
- Show the first `ComposeGreeting` Activity attempt fail
- Show Temporal automatically retry it
- Show the Workflow still complete successfully

## 5. Run tests

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go test ./...
```
