# Presentation Setup

This demo is intended to run on Temporal Cloud for the presentation.

The local Temporal dev server is still supported, but it is the fallback path, not the main one.

References:

- https://docs.temporal.io/
- https://docs.temporal.io/cloud/get-started
- https://docs.temporal.io/develop/go/client/temporal-client
- https://learn.temporal.io/getting_started/go/hello_world_in_go/

## Intended path: Temporal Cloud

## 1. Gather the three Cloud values you need

Before the demo, have these ready:

- `TEMPORAL_NAMESPACE`
- `TEMPORAL_ADDRESS`
- `TEMPORAL_API_KEY`

Expected endpoint format:

```text
<namespace_id>.<account_id>.tmprl.cloud:7233
```

Expected namespace format:

```text
<namespace_id>.<account_id>
```

### How to get `TEMPORAL_NAMESPACE`

According to the Temporal Cloud Namespaces docs, the full Namespace ID is:

```text
<namespace-name>.<account-id>
```

The docs say this full Namespace ID is shown in the Namespace list in the Temporal Cloud UI.

UI path:

1. Log in to `https://cloud.temporal.io`
2. Open `Namespaces` from the left navigation
3. Find your namespace in the list
4. Copy the full Namespace ID shown there

Example:

```text
accounting-production.f45a2
```

### How to get `TEMPORAL_ADDRESS`

The Temporal Cloud docs recommend using the Namespace endpoint in this format:

```text
<namespace>.<account>.tmprl.cloud:7233
```

The docs say you can copy the gRPC endpoint from the Namespace detail page:

1. Log in to `https://cloud.temporal.io`
2. Open `Namespaces`
3. Click your namespace name
4. On the Namespace detail page, click `Connect` in the top right
5. Copy the gRPC address

This copied gRPC address is the value for `TEMPORAL_ADDRESS`.

### How to get `TEMPORAL_API_KEY`

The Temporal Cloud docs say user API keys can be created in the Cloud UI from `Profile Page -> API Keys`, and account owners or admins can manage them from `Settings -> API Keys`.

UI path for your own user key:

1. Log in to `https://cloud.temporal.io`
2. Open your `Profile Page`
3. Go to `API Keys`
4. Click `Create API key`
5. Enter a name, description, and expiration date
6. Click `Generate API Key`
7. Copy the key immediately and store it safely

Important:

- The docs note that the API key value is shown only once.
- If your account has API key creation restricted, you may need an Account Owner, Global Administrator, or Namespace Admin to help create the key.

### If you only know the namespace name, but not the account ID

The Temporal Cloud docs say you can retrieve the Account ID from the UI:

1. Log in to `https://cloud.temporal.io`
2. Click your account avatar in the top right
3. Copy the Cloud Account ID from the profile menu

Then combine:

```text
TEMPORAL_NAMESPACE=<namespace-name>.<account-id>
```

## 2. Export the Cloud connection variables

Open terminal 1:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
```

What to mention while presenting:

- The demo code does not need to change between local and cloud.
- The main difference is connection configuration.
- Temporal Cloud replaces the need for a local dev server.

## 3. Start the Worker

In the same terminal or a new one with the same env vars:

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run worker/main.go
```

What to mention:

- The Worker polls the task queue.
- It hosts both the Workflow code and the Activity implementations.
- In this presentation path, it is connected to Temporal Cloud.

## 4. Start the Workflow

Open terminal 2 and export the same variables there:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go Jose
```

Expected result:

```text
Hello, Jose! Temporal retried safely and completed the workflow.
```

## 5. Demo retries in Temporal Cloud

Run the same workflow with a simulated transient failure:

```bash
export TEMPORAL_ADDRESS="<namespace_id>.<account_id>.tmprl.cloud:7233"
export TEMPORAL_NAMESPACE="<namespace_id>.<account_id>"
export TEMPORAL_API_KEY="<your-api-key>"
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go --retry-demo Jose
```

What to show:

- open the Workflow Execution in Temporal Cloud
- show the first `ComposeGreeting` Activity attempt fail
- show Temporal automatically retry it
- show the Workflow still complete successfully

## 6. Run tests

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go test ./...
```

## Optional fallback: local Temporal dev server

Use this only if you want to run the same demo locally instead of against Temporal Cloud.

### 1. Start the local Temporal server

```bash
temporal server start-dev
```

Local UI:

```text
http://localhost:8233
```

### 2. Start the Worker

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run worker/main.go
```

### 3. Start the Workflow

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go Jose
```

### 4. Retry demo locally

```bash
cd /Users/josewhite/code/learning/hello-retry-presentation-go
go run client/main.go --retry-demo Jose
```
