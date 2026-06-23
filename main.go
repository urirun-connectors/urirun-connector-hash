// Author: Tom Sapletta · https://tom.sapletta.com
// Part of the ifURI solution.
//
// A urirun connector written in Go. urirun connectors are polyglot: the runtime
// only needs a v2 bindings JSON document and an executable the argv-template
// adapter can invoke. This binary emits its own bindings/manifest and answers
// the hash:// route.

package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

//go:embed connector.manifest.json
var manifestJSON []byte

const (
	connectorID = "hash"
	routeSHA256 = "hash://host/text/query/sha256"
)

func emit(payload any) {
	out, _ := json.MarshalIndent(payload, "", "  ")
	fmt.Println(string(out))
}

func bindings() map[string]any {
	return map[string]any{
		"version": "urirun.bindings.v2",
		"bindings": map[string]any{
			routeSHA256: map[string]any{
				"adapter": "argv-template",
				"argv":    []string{"urirun-connector-hash", "sha256", "--text", "{text}"},
				"inputSchema": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"title":                "sha256Input",
					"properties": map[string]any{
						"text": map[string]any{"type": "string", "default": "", "title": "Text"},
					},
				},
				"kind": "command",
				"meta": map[string]any{"connector": connectorID, "label": "SHA-256 of text"},
				"uri":  routeSHA256,
			},
		},
	}
}

// flagValue returns the value following --name in args, or "".
func flagValue(args []string, name string) string {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "--"+name {
			return args[i+1]
		}
	}
	return ""
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: urirun-connector-hash {sha256|bindings|manifest}")
		os.Exit(1)
	}
	switch args[0] {
	case "sha256":
		text := flagValue(args[1:], "text")
		sum := sha256.Sum256([]byte(text))
		emit(map[string]any{
			"ok":        true,
			"connector": connectorID,
			"algorithm": "sha256",
			"length":    len(text),
			"hex":       hex.EncodeToString(sum[:]),
		})
	case "bindings":
		emit(bindings())
	case "manifest":
		var manifest any
		if err := json.Unmarshal(manifestJSON, &manifest); err != nil {
			fmt.Fprintln(os.Stderr, "bad embedded manifest:", err)
			os.Exit(2)
		}
		emit(manifest)
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		os.Exit(1)
	}
}
