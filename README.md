# jsonflat

JSON flatten and unflatten with dot and bracket paths, a configurable
separator and depth limit, and a keys-only mode for schema sketching.
Round trips are exact for any JSON value: empty containers, empty keys,
keys containing dots or brackets, nulls, and numbers too big for a
float all survive. Pure local computation, Go standard library only.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## Install

```
go install github.com/CloudCorpRecords/jsonflat@v0.1.0
```

## CLI

```
echo '{"user":{"name":"Rene","tags":["go","mcp"]},"n":3}' | jsonflat flatten --compact
# {"n":3,"user.name":"Rene","user.tags[0]":"go","user.tags[1]":"mcp"}

echo '{"n":3,"user.name":"Rene","user.tags[0]":"go"}' | jsonflat unflatten
jsonflat keys config.json
jsonflat flatten --sep / --depth 2 config.json
```

Input is a file argument or stdin. Output keys sort, so the same input
always prints the same bytes.

## Path grammar

- Object keys join with the separator (default `.`); array indices
  append in brackets: `user.tags[0]`, `matrix[1][2]`, `[0].id` for a
  root array.
- A key containing the separator, a bracket, a backslash, or `$` is
  backslash-escaped, so `{"a.b":1}` flattens to `{"a\\.b":1}` and
  comes back as one key, not two levels.
- An empty key is written `\e`. A root scalar, empty object, or empty
  array uses the single key `$`.
- Empty objects and arrays inside a document are leaves, so they are
  never lost. Numbers keep their exact source text (`1.50e3` stays
  `1.50e3`, a 30-digit integer stays whole).
- `--depth N` stops flattening below depth N and keeps the subtree as
  the leaf value; unflatten needs no matching flag.
- Unflatten refuses conflicts instead of overwriting: a leaf where a
  container must go (null counts as a real leaf), an object key where
  an array sits, `$` with company, malformed paths, and absurd array
  indices are all errors. Gaps in array indices fill with null.

## MCP

`jsonflat mcp` serves `json_flatten`, `json_unflatten`, and `json_keys`
over stdio. Documents travel as JSON text, so number text is preserved
end to end.

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
