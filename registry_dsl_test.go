package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

func shaFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func TestConnectorRegistryDSL(t *testing.T) {
	manifestBytes, err := os.ReadFile("connector.manifest.json")
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest struct {
		Routes []string `json:"routes"`
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}

	projPath := "generated/hash-routes.projection.json"
	metaPath := "generated/hash-routes.projection.json.meta.json"
	toonPath := "generated/hash-routes.toon"
	specPath := "connector.registry.policy"

	projBytes, err := os.ReadFile(projPath)
	if err != nil {
		t.Fatalf("read projection: %v", err)
	}
	var proj struct {
		Entries []struct {
			URI     string   `json:"uri"`
			Effects []string `json:"effects"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(projBytes, &proj); err != nil {
		t.Fatalf("unmarshal projection: %v", err)
	}

	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	var meta struct {
		EntryCount     int    `json:"entryCount"`
		ArtifactSha256 string `json:"artifactSha256"`
		SpecSha256     string `json:"specSha256"`
		ExtraArtifacts []struct {
			ArtifactSha256 string `json:"artifactSha256"`
		} `json:"extraArtifacts"`
	}
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		t.Fatalf("unmarshal meta: %v", err)
	}

	expected := append([]string(nil), manifest.Routes...)
	sort.Strings(expected)
	actual := make([]string, 0, len(proj.Entries))
	for _, e := range proj.Entries {
		actual = append(actual, e.URI)
		wantEffect := "read"
		if strings.Contains(e.URI, "/command/") {
			wantEffect = "write"
		}
		if len(e.Effects) != 1 || e.Effects[0] != wantEffect {
			t.Fatalf("unexpected effects for %s: %v", e.URI, e.Effects)
		}
	}
	sort.Strings(actual)
	if len(actual) != len(expected) || meta.EntryCount != len(expected) {
		t.Fatalf("count mismatch: got %d / meta %d, want %d", len(actual), meta.EntryCount, len(expected))
	}
	for i := range expected {
		if actual[i] != expected[i] {
			t.Fatalf("route[%d] = %s, want %s", i, actual[i], expected[i])
		}
	}
	if meta.ArtifactSha256 != shaFile(t, projPath) {
		t.Fatalf("artifactSha256 mismatch")
	}
	if meta.SpecSha256 != shaFile(t, specPath) {
		t.Fatalf("specSha256 mismatch")
	}
	if len(meta.ExtraArtifacts) == 0 || meta.ExtraArtifacts[0].ArtifactSha256 != shaFile(t, toonPath) {
		t.Fatalf("toon artifactSha256 mismatch")
	}
}
