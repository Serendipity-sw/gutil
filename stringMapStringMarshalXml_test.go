package gutil

import (
	"encoding/xml"
	"testing"
)

func TestLoadFileMarshalXML(t *testing.T) {
	type payload struct {
		Value string `xml:"value"`
	}
	input := LoadFile{"value": "<&> 中文"}
	b, err := xml.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var got payload
	if err := xml.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Value != input["value"] {
		t.Fatalf("got %q, want %q", got.Value, input["value"])
	}
}
