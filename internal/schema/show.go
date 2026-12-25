package schema

import (
	"encoding/json"
	"fmt"
	"os"
)

type ShowDocument struct {
	Name       string                 `json:"name"`
	Category   string                 `json:"category"`
	Settings   ShowSettings           `json:"settings"`
	Timestamps ShowTimestamps         `json:"timestamps"`
	Meta       map[string]string      `json:"meta"`
	Slides     map[string]Slide       `json:"slides"`
	Layouts    map[string]SlideLayout `json:"layouts"`
}

type ShowSettings struct {
	ActiveLayout string  `json:"activeLayout"`
	Template     *string `json:"template"`
}

type ShowTimestamps struct {
	Created  int64  `json:"created"`
	Modified *int64 `json:"modified"`
	Used     *int64 `json:"used"`
}

type Slide struct {
	Group string      `json:"group"`
	Notes string      `json:"notes"`
	Items []SlideItem `json:"items"`
}

type SlideItem struct {
	Type  string   `json:"type"`
	Lines []string `json:"lines"`
}

type SlideLayout struct {
	Name   string           `json:"name"`
	Slides []SlideLayoutRef `json:"slides"`
}

type SlideLayoutRef struct {
	ID string `json:"id"`
}

type VerseRef struct {
	Book    string
	Chapter int
	Verse   int
}

func (v VerseRef) String() string {
	return fmt.Sprintf("%s.%d.%d", v.Book, v.Chapter, v.Verse)
}

func LoadShowFile(path string) (*ShowDocument, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc ShowDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}
