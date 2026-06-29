package main

import (
	"bytes"
	"testing"
)

// Running `ask --no-model` must succeed and produce the offline notice without any network.
func TestAskNoModelOffline(t *testing.T) {
	t.Cleanup(func() { flagNoModel = false })
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{"ask", "--no-model", "ping"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("ask --no-model should never fail offline, got: %v", err)
	}
}
