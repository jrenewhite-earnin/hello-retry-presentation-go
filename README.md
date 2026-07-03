# Hello Retry Presentation Demo in Go

A small Temporal Go demo built for live presentations, workshops, and quick team walkthroughs.

This repo is intended to run on Temporal Cloud. A local Temporal dev server is still supported as a fallback option.

This sample keeps the code intentionally short while still showing the core Temporal story:

- a Workflow orchestrates the business flow
- Activities do the real work
- a Worker hosts both
- a client starts the Workflow
- Temporal automatically retries a transient Activity failure

## Why this repo exists

The official Temporal docs and Learn tutorials are great, but sometimes you want a demo that is:

- small enough to explain in a few minutes
- easy to run locally
- simple to paste live during a presentation
- clear enough to show retry behavior in the Temporal UI

This repo is that version.

## What the demo does

The Workflow calls two Activities:

1. `ComposeGreeting`
2. `BuildMessage`

If you run the client with `--retry-demo`, the first Activity fails on purpose on attempt 1. Temporal then retries it automatically based on the Workflow's `RetryPolicy`, and the execution still completes successfully.

That gives you a clean way to show durable execution without writing custom retry loops.

## Quick Start

These steps assume the intended presentation path: Temporal Cloud.

### 1. Export Temporal Cloud connection variables

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
```

If you need help finding those values in Temporal Cloud, use [docs/01-local-setup.md](docs/01-local-setup.md), which now includes the UI steps for copying the Namespace ID, gRPC endpoint, and API key.

### 2. Start the Worker

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run worker/main.go
```

### 3. Run the happy path

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go Jose
```

### 4. Run the retry demo

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go --retry-demo Jose
```

### Optional fallback: run locally instead

If you want to run the same demo without Temporal Cloud:

```bash
temporal server start-dev
```

Then run the same Worker and client commands above without the Cloud environment variables. The local UI will be available at `http://localhost:8233`.

## What to show in the UI

Open the Workflow Execution in Temporal Cloud and show:

- the Workflow Execution timeline
- the failed first `ComposeGreeting` Activity attempt
- the automatic retry
- the final successful Workflow completion

This is the moment where the demo usually clicks for people.

## Project Layout

```text
.
├── activity.go
├── workflow.go
├── workflow_test.go
├── shared.go
├── client/
│   └── main.go
├── worker/
│   └── main.go
└── docs/
    ├── 01-local-setup.md
    ├── 02-presentation-script.md
    ├── 03-copy-paste-code.md
    └── 04-temporal-cloud-optional.md
```

## Presentation-Friendly Docs

- [Local setup](docs/01-local-setup.md)
- [Presentation script](docs/02-presentation-script.md)
- [Copy/paste code blocks](docs/03-copy-paste-code.md)
- [Optional Temporal Cloud setup](docs/04-temporal-cloud-optional.md)

## Run Tests

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go test ./...
```

## Optional: Run on Temporal Cloud

This repo also supports a local fallback path with `temporal server start-dev`.

Temporal Cloud connection uses:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
```

Then run the same Worker and client commands as above.

For the full intended presentation path, see [docs/01-local-setup.md](docs/01-local-setup.md).

For Cloud-specific notes, see [docs/04-temporal-cloud-optional.md](docs/04-temporal-cloud-optional.md).

## References

This sample was shaped around the current Temporal docs and Learn pages:

- https://docs.temporal.io/
- https://docs.temporal.io/develop/go/client/temporal-client
- https://docs.temporal.io/cloud/get-started
- https://learn.temporal.io/getting_started/go/hello_world_in_go/
