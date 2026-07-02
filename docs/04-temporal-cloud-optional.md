# Optional: Run the Demo on Temporal Cloud

This project defaults to local development. If you want to use Temporal Cloud for the presentation, this project also supports direct environment-variable configuration.

References:

- https://docs.temporal.io/cloud/get-started
- https://docs.temporal.io/develop/go/client/temporal-client

## What the docs say

Temporal Cloud setup is:

1. Sign up for Temporal Cloud.
2. Create a Namespace.
3. Set up clients and workers.
4. Run your first Workflow.

The docs currently recommend API keys when you're not sure whether to use API keys or mTLS.

## Export Cloud connection variables

Replace the placeholders with your real values:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
```

## Run the Worker and client against Temporal Cloud

Open terminal 1:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run worker/main.go
```

Open terminal 2:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go Jose
```

To demonstrate retries:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go --retry-demo Jose
```

## Suggested presentation note

The application code does not need business-logic changes to move from local development to Temporal Cloud. You mainly update connection configuration.
