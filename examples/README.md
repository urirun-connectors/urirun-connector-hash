# hash connector — examples

Go SHA-256 connector.

## Install
```bash
# Go SHA-256 connector. Build/install it, then run via urirun (quickstart.sh sets up the shim).
```
`urirun install` resolves catalog ids via connect.ifuri.com; `--catalog <url>` points at a
local/on-prem registry; a full package name / git URL / path falls back to `pip install`.

## Run
```bash
# Go SHA-256 connector. (hash://) — no Python entry point, so emit bindings from its CLI:
./urirun-connector-hash bindings > /tmp/hash.b.json
urirun compile /tmp/hash.b.json --out /tmp/hash.reg.json
urirun run 'hash://host/text/query/sha256' /tmp/hash.reg.json --payload '{"text": "ifuri"}' --execute --allow 'hash://*'
```

## Inspect the runtime (no path — like error:// / log://)
```bash
urirun list | grep 'hash://'                                   # this connector's routes
urirun run 'registry://local/routes/query/list' --payload '{"scheme":"hash"}' --allow 'registry://*'
urirun run 'registry://local/bindings/query/show' --payload '{"uri":"hash://host/text/query/sha256"}' --allow 'registry://*'   # full typed contract
urirun errors                                                      # recent runtime errors (error://)
```

## Generate a client / API surface from the binding
```bash
urirun discover | urirun gen openapi - --out openapi.json   # OpenAPI 3 (one path per route)
urirun discover | urirun gen proto   - --out service.proto  # protobuf + gRPC (typed rpc per route)
urirun discover | urirun gen client  - --out client.py      # typed Python client
```
