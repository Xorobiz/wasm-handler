package main

import (
	"testing"
)

func TestFormRedisKeyDistinguishesDocuments(t *testing.T) {
	first := FormRedisKey("ab", "c")
	second := FormRedisKey("a", "bc")

	if first == second {
		t.Fatal("different source documents produced the same cache key")
	}
	if len(first) != 64 {
		t.Fatalf("expected a SHA-256 hex key, got %q", first)
	}
}

func TestBase64RoundTrip(t *testing.T) {
	encoded := base64Encoder("sorobix")
	decoded, err := base64Decoder(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != "sorobix" {
		t.Fatalf("expected sorobix, got %q", decoded)
	}
}

func TestParseInputMessageAsProjectDirectory(t *testing.T) {
	input := []byte(`{"CargoToml":"W3BhY2thZ2VdCg==","MainRs":"Zm4gbWFpbigpIHt9Cg=="}`)
	project, err := ParseInputMessageAsProjectDirectory(input)
	if err != nil {
		t.Fatal(err)
	}
	if project.CargoToml != "[package]\n" {
		t.Fatalf("unexpected Cargo.toml: %q", project.CargoToml)
	}
	if project.MainRs != "fn main() {}\n" {
		t.Fatalf("unexpected Rust source: %q", project.MainRs)
	}
}
