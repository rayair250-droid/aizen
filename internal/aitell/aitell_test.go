package aitell

import "testing"

func TestScoresAITells(t *testing.T) {
	aiText := "Furthermore, it is important to note that this approach—which is robust, scalable, and elegant—delves into the nuances. Moreover, I would be happy to help."
	human := "I tried it. It broke on line 4. Here is the fix."
	rAI := Score(aiText)
	rHuman := Score(human)
	if rAI.Score <= rHuman.Score {
		t.Fatalf("AI text (%d) should score higher than human (%d)", rAI.Score, rHuman.Score)
	}
	if len(rAI.Tells) == 0 {
		t.Fatal("AI text should produce flagged tells")
	}
}

func TestCleanTextLowScore(t *testing.T) {
	if r := Score("fixed the bug, pushed."); r.Score != 0 {
		t.Fatalf("plain text should score 0, got %d (%v)", r.Score, r.Tells)
	}
}
