package web

import (
	"bytes"
	"testing"
)

func TestBuildPageUsesEveryFile(t *testing.T) {
	page, err := buildPage()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(page, []byte("/*CSS*/")) || bytes.Contains(page, []byte("/*JS*/")) {
		t.Fatal("a placeholder was not replaced")
	}
	entries, err := assets.ReadDir("ui/js")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(jsFiles) {
		t.Fatalf("ui/js has %d files, jsFiles lists %d", len(entries), len(jsFiles))
	}
}
