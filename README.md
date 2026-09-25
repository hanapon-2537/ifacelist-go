# ifacelist-go

`ifacelist-go` lists network interfaces with their index, MTU, operational state, and assigned addresses in a stable table. It reads interface metadata from the Go standard library and sorts rows by interface index, then by name, so repeated runs produce comparable output.

## Quick start

```sh
go run . --up-only
```

Build a local binary:

```sh
go build -o ifacelist .
./ifacelist
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--up-only` | `false` | Include only interfaces whose `net.FlagUp` bit is set. |
| `-h`, `--help` | | Print usage and exit with status 2. |

Positional arguments are not used. The command always reads the host interface table.

## Output

Rows are sorted by numeric interface index and then by name. Addresses are sorted lexicographically and joined with commas. An interface with no reported addresses displays `-`.

```text
NAME     INDEX  MTU    STATE  ADDRESSES
lo       1      65536  up     127.0.0.1/8,::1/128
eth0     2      1500   up     192.0.2.10/24,fe80::1/64
wg0      7      1420   down   -
```

The header is always printed. With `--up-only`, down interfaces are removed before rendering; the remaining rows keep the same order.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Interface table rendered successfully. |
| `1` | The host interface table or an address list could not be read. |
| `2` | Command-line usage error, handled by the `flag` package. |

## Development

```sh
gofmt -l .
go vet ./...
go test ./...
```

The implementation uses only the Go standard library and has no cgo dependency. Tests exercise sorting, up-state filtering, address formatting, and the empty-address fallback with in-memory records.
