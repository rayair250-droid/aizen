package bm25

import (
	"math"
	"sort"
	"strings"
)

const (
	k1 = 1.5
	b  = 0.75
)

type Index struct {
	docs   [][]string     // tokenised documents
	df     map[string]int // document frequency per term
	avgLen float64
	nDocs  int
}

func tokenize(s string) []string {
	return strings.Fields(strings.ToLower(s))
}

// New builds a BM25 index over the given documents (chunk texts).
func New(docs []string) *Index {
	idx := &Index{df: map[string]int{}, nDocs: len(docs)}
	total := 0
	for _, d := range docs {
		toks := tokenize(d)
		idx.docs = append(idx.docs, toks)
		total += len(toks)
		seen := map[string]bool{}
		for _, tk := range toks {
			if !seen[tk] {
				idx.df[tk]++
				seen[tk] = true
			}
		}
	}
	if len(docs) > 0 {
		idx.avgLen = float64(total) / float64(len(docs))
	}
	if idx.avgLen == 0 {
		idx.avgLen = 1
	}
	return idx
}

func (idx *Index) score(qTerms []string, docID int) float64 {
	doc := idx.docs[docID]
	tf := map[string]int{}
	for _, tk := range doc {
		tf[tk]++
	}
	dl := float64(len(doc))
	var s float64
	for _, q := range qTerms {
		n := idx.df[q]
		if n == 0 {
			continue
		}
		idf := math.Log(1 + (float64(idx.nDocs)-float64(n)+0.5)/(float64(n)+0.5))
		f := float64(tf[q])
		s += idf * (f * (k1 + 1)) / (f + k1*(1-b+b*dl/idx.avgLen))
	}
	return s
}

// TopN returns the doc indices of the n highest-scoring documents for query.
// Documents with zero score are excluded.
func (idx *Index) TopN(query string, n int) []int {
	qTerms := tokenize(query)
	type sc struct {
		id    int
		score float64
	}
	var scores []sc
	for i := range idx.docs {
		if s := idx.score(qTerms, i); s > 0 {
			scores = append(scores, sc{i, s})
		}
	}
	sort.SliceStable(scores, func(a, b int) bool { return scores[a].score > scores[b].score })
	if n > len(scores) {
		n = len(scores)
	}
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = scores[i].id
	}
	return out
}
