package schema_test

import (
	"bufio"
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

	tsvPath := filepath.Join("..", "..", "fixtures", "scriptures", "bbe_public_domain.tsv")
	f, err := os.Open(tsvPath)
	if err != nil {
		t.Fatalf("open Public Domain scripture fixture failed: %v", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	verses := 0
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
	if verses < 31000 {
		t.Fatalf("expected >= 31000 Public Domain verses, got %d", verses)
	}
}
