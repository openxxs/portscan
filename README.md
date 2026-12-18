# portscan

`portscan` is a small Linux utility that prints local ports that do not appear in
the kernel's socket tables. It reads the socket information exposed by procfs and
checks it against the ports in the configured ephemeral range plus a short list
of special ports.

`portscan` checks local socket tables only. It does not probe remote hosts or
reserve ports. Another process can claim a port between the check and your
application’s attempt to bind to it.

## How it works

The program reads these files under `/proc/net`:

- `raw`, `raw6`
- `tcp`, `tcp6`
- `udp`, `udp6`
- `udplite`, `udplite6`

For each table, it extracts the local port from the `local_address` field. It then
prints ports that were not found in any of the tables:

- every port from `20000` through `20009` (inclusive);
- the special ports `80`, `443`, `53`, `8080`, `2379`, and `4001`.

Each port is printed on its own line.

## Requirements

- Linux, because the program reads `/proc/net`.
- Go 1.20 or newer to build from source.

## Build and run

```sh
go build -o portscan .
./portscan
```

## Test

```sh
go test ./...
go test -race ./...
go vet ./...
```
