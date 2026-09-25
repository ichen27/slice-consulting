package search

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Document contains only source material. Evaluation labels never enter the index.
type Document struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type indexedDocument struct {
	doc    Document
	terms  map[string]int
	length int
}

// Index is immutable after construction and safe for concurrent readers.
type Index struct {
	docs          []indexedDocument
	frequencies   map[string]int
	averageLength float64
}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func NewIndex(documents []Document) *Index {
	idx := &Index{frequencies: make(map[string]int)}
	for _, doc := range documents {
		words := tokenize(doc.Text)
		terms := make(map[string]int)
		for _, word := range words {
			terms[word]++
		}
		for term := range terms {
			idx.frequencies[term]++
		}
		idx.docs = append(idx.docs, indexedDocument{doc, terms, len(words)})
		idx.averageLength += float64(len(words))
	}
	if len(idx.docs) > 0 {
		idx.averageLength /= float64(len(idx.docs))
	}
	return idx
}

// Rank uses BM25 with fixed k1=1.2 and b=0.75; ties use document IDs.
// Integer scores preserve the existing API contract; they are ranking weights,
// not confidence percentages. No answer labels or model provider are required.
func (idx *Index) Rank(query string, limit int) []Result {
	results := []Result{}
	queryTerms := make(map[string]bool)
	for _, term := range tokenize(query) {
		queryTerms[term] = true
	}
	if len(queryTerms) == 0 || idx.averageLength == 0 || limit <= 0 {
		return results
	}
	// Sorted terms keep floating-point accumulation reproducible across processes.
	terms := make([]string, 0, len(queryTerms))
	for term := range queryTerms {
		terms = append(terms, term)
	}
	sort.Strings(terms)
	for _, doc := range idx.docs {
		score := 0.0
		for _, term := range terms {
			tf := float64(doc.terms[term])
			if tf == 0 {
				continue
			}
			df := float64(idx.frequencies[term])
			n := float64(len(idx.docs))
			idf := math.Log(1 + (n-df+0.5)/(df+0.5))
			score += idf * tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(doc.length)/idx.averageLength))
		}
		if score <= 0 {
			continue
		}
		snippet, line := excerpt(doc.doc.Text, queryTerms)
		results = append(results, Result{Path: doc.doc.ID, Snippet: snippet, Line: line, Score: int(math.Round(score * 1000000))})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Path < results[j].Path
		}
		return results[i].Score > results[j].Score
	})
	if len(results) > limit {
		results = results[:limit]
	}
	return results
}

func excerpt(text string, terms map[string]bool) (string, int) {
	best, lineNo, hits := "", 0, 0
	for i, line := range strings.Split(text, "\n") {
		count := 0
		for _, word := range tokenize(line) {
			if terms[word] {
				count++
			}
		}
		if count > hits {
			best, lineNo, hits = line, i+1, count
		}
	}
	runes := []rune(best)
	if len(runes) > 220 {
		best = string(runes[:220]) + "…"
	}
	return best, lineNo
}
