# eco-community-command-center

A typed command-center engine with explicit domain commands, validation, and an execution history.

## Domain

This repository implements community operations behavior around initiatives and community-event records.

## Run

Start the browser application:

```powershell
go run ./cmd/server
```

Open `http://127.0.0.1:4173`.

Run the command-line demonstration:

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

- Typed domain model
- Explicit validation and invariants
- Deterministic core logic
- Command-line demonstration
- Unit tests
- GitHub Actions CI
