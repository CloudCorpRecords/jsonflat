# BUILD - jsonflat (Go)

Date: 2026-12-10. Lane C of the dependencies resume (Rene directives
2026-12-06, resumed 2026-12-10). Catalog spec: go-shell catalog,
jsonflat. Layout modeled on the proven cronnext staged tool.

## What it does

JSON flatten and unflatten. Dot/bracket paths, single-character separator, depth limit, keys-only mode, backslash escaping for hostile keys, empty key and root scalar handling, exact number text via json.Number, conflict errors instead of overwrites, null-filled array gaps.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: json_flatten, json_unflatten, json_keys). Go standard library only, zero external module
dependencies, no network access, deterministic explicit inputs.

## Gates (run 2026-12-10, clean go1.23.4 at ~/workspace/tools/go-clean)

```
$ gofmt -l .        (no output)
$ go vet ./...      (clean)
$ go test ./... -v -count=1
PASS
ok  github.com/CloudCorpRecords/jsonflat
```

4 test functions, all passing: 18 flatten fixtures plus separator/depth/errors, exact round trips for 9 documents under 4 option sets, unflatten fixtures and 18 conflict/malformed errors, keys and decode errors.

CLI and MCP smoke (verified live, initialize + tools/list + tools/call
+ unknown-tool error over stdio): flatten --compact -> {n, user.name, user.tags[0], user.tags[1]}; unflatten round trip exact; MCP json_flatten escapes a.b inside user.

Dedupe before build: name absent from mcp-rebuild-100/NAMES.json and
from the hold list; GitHub repo existence checked through the API at
publish time and recorded in the lane ledger.

## Files

- go.mod - module github.com/CloudCorpRecords/jsonflat, go 1.23
- flat.go - core logic
- main.go - CLI
- tools.go - MCP tool definitions and dispatch
- mcp.go - MCP stdio transport (JSON-RPC 2.0, stdlib only)
- flat_test.go - unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/jsonflat)
- BUILD.md - this record
