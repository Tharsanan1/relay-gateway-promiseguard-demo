# Relay Gateway

Relay Gateway is a small control-plane component that compiles tenant route
configuration into an immutable policy execution plan. A data-plane process
consumes the plan and executes each step.

The repository intentionally contains product code and engineering tests only.
Product documentation and historical design discussions live in separate
systems, as they commonly do in a real project.

## Development

```shell
go test ./...
```
