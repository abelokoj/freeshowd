package schema_test

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/abelokoj/freeshowd/internal/schema"
)

func TestBaselineFixtures(t *testing.T) {
	showPath := filepath.Join("..", "..", "fixtures", "shows", "amazing_grace.show.json")
	doc, err := schema.LoadShowFile(showPath)
	if err != nil {
		t.Fatalf("LoadShowFile failed: %v", err)
	}
	if len(doc.Slides) != 2 {
		t.Fatalf("expected 2 slides in baseline fixture, got %d", len(doc.Slides))
	}

	zdatPath := filepath.Join("..", "..", "fixtures", "scriptures", "bbe_public_domain.zdat")
	raw, err := os.ReadFile(zdatPath)
	if err != nil {
		t.Fatalf("read Public Domain binary scripture fixture failed: %v", err)
	}
	if len(raw) < 16 || string(raw[:5]) != "BBEPD" {
		t.Fatalf("invalid BBEPD binary header")
	}
	expectedCount := binary.LittleEndian.Uint32(raw[8:12])
	zr, err := zlib.NewReader(bytes.NewReader(raw[16:]))
	if err != nil {
		t.Fatalf("zlib.NewReader failed: %v", err)
	}
	defer zr.Close()

	sc := bufio.NewScanner(zr)
	var verses uint32
	sawHeader := false
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			if strings.Contains(line, "Public Domain") {
				sawHeader = true
			}
			continue
		}
		if strings.TrimSpace(line) != "" {
			verses++
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if !sawHeader {
		t.Fatalf("expected Public Domain header in scripture fixture")
	}
	if verses != expectedCount || verses != 31086 {
		t.Fatalf("expected 31086 Public Domain verses, got %d (header=%d)", verses, expectedCount)
	}
}
