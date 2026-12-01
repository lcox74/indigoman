package internal

import "iter"

type DocIndex struct {
	Total int
	Uniq  int
	Toks  TokFreq
}

type (
	TokFreq   map[string]int
	DocsIndex map[string]DocIndex
)

func DocumentFreq(term string, docs map[string]DocIndex) map[string]DocIndex {
	sub := make(map[string]DocIndex)
	for path, idx := range docs {
		if _, ok := idx.Toks[term]; ok {
			sub[path] = idx
		}
	}

	return sub
}

func TokenFreq(toks iter.Seq[string]) TokFreq {
	total := 0

	freq := make(map[string]int)
	for tok := range toks {
		freq[tok]++
		total++
	}

	return freq
}
