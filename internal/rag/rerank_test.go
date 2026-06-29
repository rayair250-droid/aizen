package rag

import "testing"

func TestCosine(t *testing.T) {
	if got := Cosine([]float64{1, 0}, []float64{1, 0}); got < 0.999 {
		t.Fatalf("identical vectors cosine = %f, want ~1", got)
	}
	if got := Cosine([]float64{1, 0}, []float64{0, 1}); got > 0.001 {
		t.Fatalf("orthogonal cosine = %f, want ~0", got)
	}
	if got := Cosine([]float64{1, 0}, nil); got != 0 {
		t.Fatalf("nil vector cosine = %f, want 0", got)
	}
}
