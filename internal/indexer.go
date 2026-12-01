package internal

import (
	"fmt"
	"math"
	"sort"
)

type FieldConfig struct {
	Weight float64
	B      float64
}

var DefaultFields = map[string]FieldConfig{
	"NAME":        {Weight: 5.0, B: 0.0},
	"ALIASES":     {Weight: 5.0, B: 0.0},
	"SYNOPSIS":    {Weight: 3.0, B: 0.3},
	"DESCRIPTION": {Weight: 2.0, B: 0.75},
	"EXAMPLES":    {Weight: 1.5, B: 0.5},
	"HISTORY":     {Weight: 0.5, B: 0.75},
}

type Index struct {
	Terms       map[string]*Term
	Documents   map[string]*DocumentStats
	FieldTotals map[string]int
}

// TotalDocs in the corpus (N)
func (idx *Index) TotalDocs() int {
	return len(idx.Documents)
}

// TotalUniqueTerms in the corpus
func (idx *Index) TotalUniqueTerms() int {
	return len(idx.Terms)
}

type Term struct {
	DocumentFrequency int
	Postings          map[string]*Posting
}

type Posting struct {
	FieldFrequencies map[string]int
}

type DocumentStats struct {
	FieldLengths map[string]int
}

type SearchResult struct {
	DocID string
	Score float64
}

func NewIndex() *Index {
	return &Index{
		Terms:       make(map[string]*Term),
		Documents:   make(map[string]*DocumentStats),
		FieldTotals: make(map[string]int),
	}
}

func (idx *Index) Add(doc DocumentAnalysed) {
	stats := &DocumentStats{
		FieldLengths: make(map[string]int),
	}

	for field, tokens := range doc.fields {
		stats.FieldLengths[field] = len(tokens)
		idx.FieldTotals[field] += len(tokens)

		for _, token := range tokens {
			term, exists := idx.Terms[token]

			if !exists {
				term = &Term{
					Postings: make(map[string]*Posting),
				}

				// Add a new Unique Term
				idx.Terms[token] = term
			}

			// Fetch the current usages of this term for this document
			posting, exists := term.Postings[doc.ID]

			if !exists {
				posting = &Posting{
					FieldFrequencies: make(map[string]int),
				}

				// First instance of this term in the document
				term.Postings[doc.ID] = posting
				term.DocumentFrequency++
			}

			posting.FieldFrequencies[field]++
		}
	}

	idx.Documents[doc.ID] = stats
}

func (idx *Index) AvgFieldLength(field string) float64 {
	n := len(idx.Documents)

	if n == 0 {
		return 0
	}

	return float64(idx.FieldTotals[field]) / float64(n)
}

func (idx *Index) IDF(token string) float64 {
	term, exists := idx.Terms[token]
	if !exists {
		return 0
	}

	n := float64(len(idx.Documents))
	df := float64(term.DocumentFrequency)

	return math.Log(1 + (n-df+0.5)/(df+0.5))
}

func (idx *Index) BM25F(token, docID string) float64 {
	const k1 = 1.2

	term, ok := idx.Terms[token]
	if !ok {
		return 0
	}

	posting, ok := term.Postings[docID]
	if !ok {
		return 0
	}

	doc, ok := idx.Documents[docID]
	if !ok {
		return 0
	}

	weightedTF := 0.0

	for field, frequency := range posting.FieldFrequencies {
		config, ok := DefaultFields[field]
		if !ok || config.Weight <= 0 {
			continue
		}

		tf := float64(frequency)
		dl := float64(doc.FieldLengths[field])
		avgdl := idx.AvgFieldLength(field)

		if avgdl == 0 {
			continue
		}

		norm := 1 - config.B + config.B*(dl/avgdl)

		weightedTF += config.Weight * tf / norm
	}

	if weightedTF == 0 {
		return 0
	}

	idf := idx.IDF(token)

	return idf * ((k1 + 1) * weightedTF) /
		(k1 + weightedTF)
}

func (idx *Index) Search(tokens []string) []SearchResult {
	scores := make(map[string]float64)

	for _, token := range tokens {
		term, ok := idx.Terms[token]
		if !ok {
			fmt.Println("token not found: " + token)
			continue
		}

		for docID := range term.Postings {
			scores[docID] += idx.BM25F(token, docID)
		}
	}

	results := make([]SearchResult, 0, len(scores))

	for docID, score := range scores {
		results = append(results, SearchResult{
			DocID: docID,
			Score: score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].DocID < results[j].DocID
		}

		return results[i].Score > results[j].Score
	})

	return results
}
