// JSON flatten and unflatten with dot and bracket paths.
//
// Path grammar: object keys join with the separator (default "."),
// array indices append in brackets: user.tags[0], matrix[1][2], [0].id
// for a root array. Keys that contain the separator, brackets, a
// backslash, or a dollar sign are backslash-escaped, and an empty key is
// written \e, so flatten then unflatten round-trips any JSON value.
// A root scalar, empty object, or empty array uses the single key "$".
// Empty containers nested inside are leaves, so they survive too.
// Numbers keep their exact source text (json.Number), never float64.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const serverName = "jsonflat"

type Options struct {
	Separator string // one character, default "."
	MaxDepth  int    // 0 means unlimited; 1 flattens only the root level
}

func (o Options) sep() (byte, error) {
	s := o.Separator
	if s == "" {
		s = "."
	}
	if len(s) != 1 {
		return 0, fmt.Errorf("separator %q must be a single character", s)
	}
	c := s[0]
	if c == '[' || c == ']' || c == '\\' || c == '$' || c < 33 || c > 126 ||
		c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
		return 0, fmt.Errorf("separator %q is not allowed (use punctuation such as . / _ : |)", s)
	}
	if o.MaxDepth < 0 {
		return 0, fmt.Errorf("max depth must not be negative")
	}
	return c, nil
}

// Decode parses one JSON value, preserving number text and rejecting
// trailing data.
func Decode(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("invalid JSON: trailing data after the first value")
	}
	return v, nil
}

func escapeKey(k string, sep byte) string {
	if k == "" {
		return `\e`
	}
	var b strings.Builder
	for i := 0; i < len(k); i++ {
		c := k[i]
		if c == sep || c == '[' || c == ']' || c == '\\' || c == '$' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// Flatten turns a decoded JSON value into a flat path-to-leaf map.
func Flatten(v any, opts Options) (map[string]any, error) {
	sep, err := opts.sep()
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	var walk func(path string, val any, depth int)
	walk = func(path string, val any, depth int) {
		recurse := opts.MaxDepth == 0 || depth < opts.MaxDepth
		switch t := val.(type) {
		case map[string]any:
			if len(t) == 0 || !recurse {
				out[leafPath(path)] = val
				return
			}
			for _, k := range sortedKeys(t) {
				child := escapeKey(k, sep)
				if path != "" {
					child = path + string(sep) + child
				}
				walk(child, t[k], depth+1)
			}
		case []any:
			if len(t) == 0 || !recurse {
				out[leafPath(path)] = val
				return
			}
			for i, el := range t {
				walk(fmt.Sprintf("%s[%d]", path, i), el, depth+1)
			}
		default:
			out[leafPath(path)] = val
		}
	}
	walk("", v, 0)
	return out, nil
}

func leafPath(p string) string {
	if p == "" {
		return "$"
	}
	return p
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Keys returns the sorted flat paths, for sketching a schema.
func Keys(v any, opts Options) ([]string, error) {
	flat, err := Flatten(v, opts)
	if err != nil {
		return nil, err
	}
	return sortedKeys(flat), nil
}

// --- Unflatten ------------------------------------------------------------

type step struct {
	key     string
	index   int
	isIndex bool
}

func parsePath(p string, sep byte) ([]step, error) {
	if p == "" {
		return nil, fmt.Errorf("empty path")
	}
	var steps []step
	i := 0
	needSegment := true // at the start and right after a separator
	for i < len(p) {
		switch {
		case p[i] == sep:
			if needSegment {
				return nil, fmt.Errorf("path %q has an empty segment (an empty key is written \\e)", p)
			}
			needSegment = true
			i++
			if i == len(p) {
				return nil, fmt.Errorf("path %q ends with a separator", p)
			}
		case p[i] == '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("path %q has an unclosed [", p)
			}
			num := p[i+1 : i+end]
			n, err := strconv.Atoi(num)
			if err != nil || n < 0 || num == "" {
				return nil, fmt.Errorf("path %q has a bad array index %q", p, num)
			}
			if n > 1000000 {
				return nil, fmt.Errorf("path %q array index %d is unreasonably large", p, n)
			}
			steps = append(steps, step{index: n, isIndex: true})
			needSegment = false
			i += end + 1
		case p[i] == ']':
			return nil, fmt.Errorf("path %q has a stray ]", p)
		default:
			if !needSegment {
				return nil, fmt.Errorf("path %q is missing a separator before %q", p, p[i:])
			}
			var b strings.Builder
			raw := strings.Builder{}
			for i < len(p) && p[i] != sep && p[i] != '[' {
				if p[i] == '\\' {
					if i+1 >= len(p) {
						return nil, fmt.Errorf("path %q ends with a backslash", p)
					}
					raw.WriteString(p[i : i+2])
					b.WriteByte(p[i+1])
					i += 2
					continue
				}
				if p[i] == ']' {
					return nil, fmt.Errorf("path %q has a stray ]", p)
				}
				raw.WriteByte(p[i])
				b.WriteByte(p[i])
				i++
			}
			key := b.String()
			if raw.String() == `\e` {
				key = ""
			}
			steps = append(steps, step{key: key})
			needSegment = false
		}
	}
	return steps, nil
}

// Unflatten rebuilds a value from a flat path map. Conflicting paths
// (a leaf where a container must go, an object key where an array must
// go, or the same leaf twice through different spellings) are errors,
// never silent overwrites. Gaps in array indices fill with null.
func Unflatten(flat map[string]any, opts Options) (any, error) {
	sep, err := opts.sep()
	if err != nil {
		return nil, err
	}
	if len(flat) == 0 {
		return nil, fmt.Errorf("nothing to unflatten: the flat object is empty")
	}
	if v, ok := flat["$"]; ok {
		if len(flat) > 1 {
			return nil, fmt.Errorf("path $ (the whole document) cannot appear with other paths")
		}
		return v, nil
	}
	var root any = hole{}
	for _, p := range sortedKeys(flat) {
		steps, err := parsePath(p, sep)
		if err != nil {
			return nil, err
		}
		root, err = insert(root, steps, flat[p], p)
		if err != nil {
			return nil, err
		}
	}
	return fillHoles(root), nil
}

// hole marks an array gap or the not-yet-placed root, so a real JSON
// null leaf is never mistaken for empty space a later path may claim.
type hole struct{}

func fillHoles(v any) any {
	switch t := v.(type) {
	case hole:
		return nil
	case []any:
		for i, el := range t {
			t[i] = fillHoles(el)
		}
		return t
	case map[string]any:
		for k, el := range t {
			t[k] = fillHoles(el)
		}
		return t
	}
	return v
}

func insert(node any, steps []step, value any, path string) (any, error) {
	if len(steps) == 0 {
		if _, empty := node.(hole); !empty {
			return nil, fmt.Errorf("path %q conflicts with a value already placed there", path)
		}
		return value, nil
	}
	s := steps[0]
	if s.isIndex {
		var arr []any
		switch t := node.(type) {
		case hole:
			arr = []any{}
		case []any:
			arr = t
		default:
			return nil, fmt.Errorf("path %q wants an array where another value already sits", path)
		}
		for len(arr) <= s.index {
			arr = append(arr, hole{})
		}
		child, err := insert(arr[s.index], steps[1:], value, path)
		if err != nil {
			return nil, err
		}
		arr[s.index] = child
		return arr, nil
	}
	var obj map[string]any
	switch t := node.(type) {
	case hole:
		obj = map[string]any{}
	case map[string]any:
		obj = t
	default:
		return nil, fmt.Errorf("path %q wants an object where another value already sits", path)
	}
	existing, present := obj[s.key]
	if !present {
		existing = hole{}
	}
	if len(steps) == 1 && present {
		return nil, fmt.Errorf("path %q conflicts with a value already placed there", path)
	}
	child, err := insert(existing, steps[1:], value, path)
	if err != nil {
		return nil, err
	}
	obj[s.key] = child
	return obj, nil
}

// Encode renders a value as JSON, indented by two spaces unless compact.
// Map keys sort, so output is deterministic.
func Encode(v any, compact bool) (string, error) {
	var b []byte
	var err error
	if compact {
		b, err = json.Marshal(v)
	} else {
		b, err = json.MarshalIndent(v, "", "  ")
	}
	if err != nil {
		return "", err
	}
	return string(b), nil
}
