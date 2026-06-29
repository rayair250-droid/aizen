package bm25

import "testing"

func TestRanksRelevantFirst(t *testing.T) {
	docs := []string{
		"the cat sat on the mat",
		"binary search tree balancing algorithm",
		"a dog ran in the park",
	}
	idx := New(docs)
	top := idx.TopN("binary tree", 2)
	if len(top) == 0 || top[0] != 1 {
		t.Fatalf("expected doc 1 first, got %v", top)
	}
}

func TestTopNRespectsLimit(t *testing.T) {
	idx := New([]string{"a b", "a c", "a d", "a e"})
	if got := idx.TopN("a", 2); len(got) != 2 {
		t.Fatalf("want 2 results, got %d", len(got))
	}
}
