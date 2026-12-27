# Contributing

Thanks for your interest in the Go JSON Logger.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./logger/... -v`

## Process

- Open an issue first for field name changes, slog migration, or API shape changes. Log field names are a schema, renaming breaks saved queries.
- Every behaviour change needs tests, including JSON parsing of the output line, double WriteHeader, implicit 200, panic path, and a flushing handler.
- Never log bodies, authorization headers, or query string secrets.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
