# urirun-connector-hash (Go)

A polyglot [urirun](https://github.com/if-uri/urirun) connector written in Go,
shipped as a single static binary. It proves connectors are language-agnostic:
urirun only needs a v2 bindings document and an executable to invoke.

Catalog page: <https://connect.ifuri.com/connectors/hash>

## Route

| URI | Operation |
| --- | --- |
| `hash://host/text/query/sha256` | SHA-256 digest of text (hex) |

## Build & use

```bash
go build -o urirun-connector-hash .
./urirun-connector-hash sha256 --text hello
./urirun-connector-hash bindings > hash.bindings.json
urirun compile hash.bindings.json --out hash.registry.json
urirun run 'hash://host/text/query/sha256' hash.registry.json \
  --payload '{"text":"hello"}' --execute --allow 'hash://*'
```

The manifest is embedded with `go:embed`, so the binary is self-contained.

## Test

```bash
go test ./...
```

## License

Released under the terms in [LICENSE](LICENSE).
