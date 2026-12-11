package main

import (
	"reflect"
	"testing"
)

func flatJSON(t *testing.T, in string, opts Options) string {
	t.Helper()
	v, err := Decode([]byte(in))
	if err != nil {
		t.Fatalf("Decode(%s): %v", in, err)
	}
	f, err := Flatten(v, opts)
	if err != nil {
		t.Fatalf("Flatten(%s): %v", in, err)
	}
	s, err := Encode(f, true)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFlatten(t *testing.T) {
	cases := map[string]string{
		`{"a":1}`:                     `{"a":1}`,
		`{"a":{"b":{"c":2}},"d":3}`:   `{"a.b.c":2,"d":3}`,
		`{"tags":["x","y"]}`:          `{"tags[0]":"x","tags[1]":"y"}`,
		`{"m":[[1,2],[3]]}`:           `{"m[0][0]":1,"m[0][1]":2,"m[1][0]":3}`,
		`[{"id":1},{"id":2}]`:         `{"[0].id":1,"[1].id":2}`,
		`{"a":null,"b":true,"c":"s"}`: `{"a":null,"b":true,"c":"s"}`,
		`{"empty":{},"list":[]}`:      `{"empty":{},"list":[]}`,
		`42`:                          `{"$":42}`,
		`"text"`:                      `{"$":"text"}`,
		`null`:                        `{"$":null}`,
		`{}`:                          `{"$":{}}`,
		`[]`:                          `{"$":[]}`,
		`{"a.b":1}`:                   `{"a\\.b":1}`,
		`{"a[0]":1}`:                  `{"a\\[0\\]":1}`,
		`{"":1,"a":{"":2}}`:           `{"\\e":1,"a.\\e":2}`,
		`{"$":1}`:                     `{"\\$":1}`,
		`{"big":123456789012345678901234567890,"f":1.50e3}`: `{"big":123456789012345678901234567890,"f":1.50e3}`,
		`{"z":1,"a":2}`: `{"a":2,"z":1}`,
	}
	for in, want := range cases {
		if got := flatJSON(t, in, Options{}); got != want {
			t.Errorf("Flatten(%s)=%s want %s", in, got, want)
		}
	}
	if got := flatJSON(t, `{"a":{"b":1}}`, Options{Separator: "/"}); got != `{"a/b":1}` {
		t.Errorf("sep /: %s", got)
	}
	if got := flatJSON(t, `{"a":{"b":{"c":1}},"d":[1,[2]]}`, Options{MaxDepth: 1}); got != `{"a":{"b":{"c":1}},"d":[1,[2]]}` {
		t.Errorf("depth 1: %s", got)
	}
	if got := flatJSON(t, `{"a":{"b":{"c":1}}}`, Options{MaxDepth: 2}); got != `{"a.b":{"c":1}}` {
		t.Errorf("depth 2: %s", got)
	}
	for _, sep := range []string{"..", "[", "\\", "$", "x", "1", " "} {
		v, _ := Decode([]byte(`{"a":1}`))
		if _, err := Flatten(v, Options{Separator: sep}); err == nil {
			t.Errorf("separator %q should fail", sep)
		}
	}
	if _, err := Flatten(nil, Options{MaxDepth: -1}); err == nil {
		t.Error("negative depth should fail")
	}
}

func TestRoundTrip(t *testing.T) {
	docs := []string{
		`{"user":{"name":"Rene","tags":["go","mcp"],"addr":{"city":"SF","zip":"94110"}},"n":3}`,
		`[[1,[2,[3]]],{"a":[]},{},null,true,"x"]`,
		`{"a.b":{"c[0]":1},"": {"":2},"$":3,"back\\slash":4,"\\e":5}`,
		`{"big":123456789012345678901234567890,"neg":-0.5e-10}`,
		`42`, `"s"`, `null`, `{}`, `[]`, `true`,
		`{"deep":{"a":{"b":{"c":{"d":{"e":[0,1,2,3,4,5,6,7,8,9,10]}}}}}}`,
		`{"unicode":{"caf\u00e9":"\u65e5\u672c","emoji":"\ud83c\udf89"}}`,
		`[null,null,{"x":null}]`,
	}
	for _, opts := range []Options{{}, {Separator: "/"}, {Separator: "_"}, {MaxDepth: 2}} {
		for _, doc := range docs {
			v, err := Decode([]byte(doc))
			if err != nil {
				t.Fatal(err)
			}
			f, err := Flatten(v, opts)
			if err != nil {
				t.Fatalf("Flatten %s %+v: %v", doc, opts, err)
			}
			back, err := Unflatten(f, opts)
			if err != nil {
				t.Fatalf("Unflatten %s %+v: %v", doc, opts, err)
			}
			want, _ := Encode(v, true)
			got, _ := Encode(back, true)
			if got != want {
				t.Errorf("round trip %+v\n in:  %s\n out: %s", opts, want, got)
			}
		}
	}
}

func TestUnflatten(t *testing.T) {
	unflat := func(in string) (string, error) {
		v, err := Decode([]byte(in))
		if err != nil {
			return "", err
		}
		out, err := Unflatten(v.(map[string]any), Options{})
		if err != nil {
			return "", err
		}
		return Encode(out, true)
	}
	cases := map[string]string{
		`{"a.b":1,"a.c":2}`:    `{"a":{"b":1,"c":2}}`,
		`{"a[2]":"x"}`:         `{"a":[null,null,"x"]}`, // gaps fill null
		`{"[1]":2,"[0]":1}`:    `[1,2]`,
		`{"$":[1,2]}`:          `[1,2]`,
		`{"a[10]":1,"a[2]":2}`: `{"a":[null,null,2,null,null,null,null,null,null,null,1]}`,
		`{"a":null}`:           `{"a":null}`,
	}
	for in, want := range cases {
		got, err := unflat(in)
		if err != nil || got != want {
			t.Errorf("Unflatten(%s)=%s,%v want %s", in, got, err, want)
		}
	}
	bad := []string{
		`{}`,                 // empty
		`{"a":1,"a.b":2}`,    // leaf then object
		`{"a.b":2,"a":1}`,    // sorted order still conflicts
		`{"a":null,"a.b":2}`, // null is a real leaf
		`{"a[0]":1,"a.b":2}`, // array vs object
		`{"a.b":1,"a[0]":2}`,
		`{"$":1,"a":2}`, // $ with company
		`{"a..b":1}`, `{"a.":1}`, `{".a":1}`, `{"":1}`,
		`{"a[":1}`, `{"a]":1}`, `{"a[x]":1}`, `{"a[-1]":1}`, `{"a[]":1}`,
		`{"a[0]b":1}`,       // missing separator
		`{"a[99999999]":1}`, // absurd index
		`{"[0]":1,"a":2}`,   // root array vs object
	}
	for _, in := range bad {
		if _, err := unflat(in); err == nil {
			t.Errorf("Unflatten(%s) should fail", in)
		}
	}
}

func TestKeysAndDecode(t *testing.T) {
	v, _ := Decode([]byte(`{"b":[1,2],"a":{"c":1}}`))
	keys, err := Keys(v, Options{})
	if err != nil || !reflect.DeepEqual(keys, []string{"a.c", "b[0]", "b[1]"}) {
		t.Errorf("keys = %v, %v", keys, err)
	}
	for _, in := range []string{"", "{", `{"a":}`, `{"a":1} {"b":2}`, `[1,]`, `{'a':1}`} {
		if _, err := Decode([]byte(in)); err == nil {
			t.Errorf("Decode(%q) should fail", in)
		}
	}
}
