// ekb-bench evaluates the production ranker over caller-supplied source documents.
// It deliberately accepts no answers or relevance labels.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slice-consulting/internal/search"
	"strings"
)

type request struct {
	ID        string            `json:"id"`
	Query     string            `json:"query"`
	Documents []search.Document `json:"documents"`
	K         int               `json:"k"`
}
type prediction struct {
	ID     string   `json:"id"`
	IDs    []string `json:"ranked_ids"`
	Scores []int    `json:"scores"`
}

func run(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 128*1024*1024)
	encoder := json.NewEncoder(out)
	for scanner.Scan() {
		var req request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			return fmt.Errorf("invalid request: %w", err)
		}
		if req.ID == "" || strings.TrimSpace(req.Query) == "" || req.K < 1 || req.K > 100 || len(req.Documents) == 0 {
			return fmt.Errorf("id, query, documents and k in [1,100] required")
		}
		seen := map[string]bool{}
		for _, doc := range req.Documents {
			if doc.ID == "" || seen[doc.ID] {
				return fmt.Errorf("document IDs must be nonempty and unique")
			}
			seen[doc.ID] = true
		}
		result := prediction{ID: req.ID, IDs: []string{}, Scores: []int{}}
		for _, hit := range search.NewIndex(req.Documents).Rank(req.Query, req.K) {
			result.IDs = append(result.IDs, hit.Path)
			result.Scores = append(result.Scores, hit.Score)
		}
		if err := encoder.Encode(result); err != nil {
			return err
		}
	}
	return scanner.Err()
}
func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
