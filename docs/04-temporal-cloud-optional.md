# Temporal Cloud Setup Notes

This project is intended to run on Temporal Cloud for the presentation. This file keeps the Cloud-specific setup in one place.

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

## Where those values come from

### `TEMPORAL_NAMESPACE`

Copy the full Namespace ID from the Namespace list in the Temporal Cloud UI. The docs describe this as:

```text
<namespace-name>.<account-id>
```

### `TEMPORAL_ADDRESS`

Open your Namespace details page in Temporal Cloud, click `Connect`, and copy the gRPC endpoint. The docs recommend the Namespace endpoint format:

```text
<namespace>.<account>.tmprl.cloud:7233
```

### `TEMPORAL_API_KEY`

Create a user API key in the Temporal Cloud UI from `Profile Page -> API Keys`, or use an admin-managed key if that matches how your team handles access. Copy it when it is created because the docs note the value is shown only once.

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
