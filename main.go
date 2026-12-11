// jsonflat: JSON flatten and unflatten.
//
// Usage:
//
//	jsonflat flatten   [--sep .] [--depth N] [--compact] [file]
//	jsonflat unflatten [--sep .] [--compact] [file]
//	jsonflat keys      [--sep .] [--depth N] [file]
//	jsonflat mcp
//
// Input is the named file, or stdin. Output is deterministic: keys sort,
// numbers keep their exact source text.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "jsonflat:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	switch args[0] {
	case "flatten", "unflatten", "keys":
		return cmd(args[0], args[1:])
	case "mcp":
		return serveMCP()
	case "-h", "--help", "help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `jsonflat - JSON flatten and unflatten

Commands:
  flatten [flags] [file]     Nested JSON to a flat path map.
  unflatten [flags] [file]   Flat path map back to nested JSON.
  keys [flags] [file]        Sorted flat paths only, one per line.
  mcp                        Serve json_flatten, json_unflatten, json_keys.

Flags:
  --sep .        Separator character (default ".").
  --depth N      Stop flattening below depth N (0 = unlimited).
  --compact      Single-line JSON output.

Paths look like user.tags[0] and matrix[1][2]. Keys containing the
separator, brackets, backslash, or $ are backslash-escaped; an empty
key is \e; a root scalar uses $. Round trips are exact, including
empty containers and big numbers.
`)
}

func cmd(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	sep := fs.String("sep", ".", "separator character")
	depth := fs.Int("depth", 0, "max depth, 0 unlimited")
	compact := fs.Bool("compact", false, "compact output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var data []byte
	var err error
	switch fs.NArg() {
	case 0:
		data, err = io.ReadAll(os.Stdin)
	case 1:
		data, err = os.ReadFile(fs.Arg(0))
	default:
		return fmt.Errorf("%s takes at most one file", name)
	}
	if err != nil {
		return err
	}
	v, err := Decode(data)
	if err != nil {
		return err
	}
	opts := Options{Separator: *sep, MaxDepth: *depth}
	var out any
	switch name {
	case "flatten":
		out, err = Flatten(v, opts)
	case "keys":
		var keys []string
		keys, err = Keys(v, opts)
		if err != nil {
			return err
		}
		for _, k := range keys {
			fmt.Println(k)
		}
		return nil
	case "unflatten":
		m, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("unflatten needs a flat JSON object at the root")
		}
		out, err = Unflatten(m, opts)
	}
	if err != nil {
		return err
	}
	s, err := Encode(out, *compact)
	if err != nil {
		return err
	}
	fmt.Println(s)
	return nil
}
