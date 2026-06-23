// Author: Tom Sapletta · https://tom.sapletta.com
// Part of the ifURI solution.

package main

import "testing"

func TestFlagValue(t *testing.T) {
	args := []string{"sha256", "--text", "hello"}
	if got := flagValue(args, "text"); got != "hello" {
		t.Fatalf("flagValue = %q, want hello", got)
	}
	if got := flagValue(args, "missing"); got != "" {
		t.Fatalf("flagValue(missing) = %q, want empty", got)
	}
}

func TestBindingsShape(t *testing.T) {
	b := bindings()
	if b["version"] != "urirun.bindings.v2" {
		t.Fatalf("version = %v", b["version"])
	}
	routes := b["bindings"].(map[string]any)
	if _, ok := routes[routeSHA256]; !ok {
		t.Fatalf("missing route %s", routeSHA256)
	}
}
