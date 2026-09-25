package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunRetrievesWithoutLabels(t *testing.T) {
	in := `{"id":"q1","query":"release owner","documents":[{"id":"a","text":"release owner Morgan"},{"id":"b","text":"lunch plans"}],"k":1}` + "\n"
	var out bytes.Buffer
	if err := run(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	var got struct {
		ID  string   `json:"id"`
		IDs []string `json:"ranked_ids"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != "q1" || len(got.IDs) != 1 || got.IDs[0] != "a" {
		t.Fatalf("bad prediction %+v", got)
	}
}
func TestRunRejectsInvalidRecords(t *testing.T) {
	for _, record := range []string{`{}`, `{"id":"q","query":"x","documents":[{"id":"a","text":"x"},{"id":"a","text":"y"}],"k":5}`, `{"id":"q","query":"x","documents":[{"id":"a","text":"x"}],"k":0}`} {
		var out bytes.Buffer
		if run(strings.NewReader(record+"\n"), &out) == nil {
			t.Fatalf("accepted %s", record)
		}
	}
}
