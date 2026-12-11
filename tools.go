package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

var errUnknownTool = errors.New("unknown tool")

func schema(doc string) map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{
		"json":      map[string]any{"type": "string", "description": doc},
		"separator": map[string]any{"type": "string", "description": "Single separator character, default ."},
		"maxDepth":  map[string]any{"type": "integer", "description": "Flatten only: stop below this depth, 0 unlimited."},
		"compact":   map[string]any{"type": "boolean", "description": "Single-line output."},
	}, "required": []string{"json"}}
}

var toolDefs = []map[string]any{
	{"name": "json_flatten", "description": "Flatten nested JSON text into a path-to-leaf object (user.tags[0] style).", "inputSchema": schema("JSON text to flatten.")},
	{"name": "json_unflatten", "description": "Rebuild nested JSON from a flat path object; conflicts are errors.", "inputSchema": schema("Flat JSON object text.")},
	{"name": "json_keys", "description": "List the sorted flat paths of a JSON document, for schema sketching.", "inputSchema": schema("JSON text to inspect.")},
}

func callTool(name string, raw json.RawMessage) (string, error) {
	var args struct {
		JSON      string `json:"json"`
		Separator string `json:"separator"`
		MaxDepth  int    `json:"maxDepth"`
		Compact   bool   `json:"compact"`
	}
	_ = json.Unmarshal(raw, &args)
	if name != "json_flatten" && name != "json_unflatten" && name != "json_keys" {
		return "", errUnknownTool
	}
	v, err := Decode([]byte(args.JSON))
	if err != nil {
		return "", err
	}
	opts := Options{Separator: args.Separator, MaxDepth: args.MaxDepth}
	switch name {
	case "json_flatten":
		out, err := Flatten(v, opts)
		if err != nil {
			return "", err
		}
		return Encode(out, args.Compact)
	case "json_keys":
		keys, err := Keys(v, opts)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(map[string]any{"keys": keys})
		return string(b), nil
	default:
		m, ok := v.(map[string]any)
		if !ok {
			return "", fmt.Errorf("unflatten needs a flat JSON object at the root")
		}
		out, err := Unflatten(m, opts)
		if err != nil {
			return "", err
		}
		return Encode(out, args.Compact)
	}
}
