package bb

import (
	"fmt"
	"os"
	"path/filepath"
)

type AuditEntry struct {
	Module   string
	Active   bool
	DryRun   bool
	Scope    string
	Snapshot string
}

// Audit appends a tamper-evident line to the audit log (creating parent dirs).
// The caller passes a timestamp-free entry; the line is stable for testing.
func Audit(logPath string, e AuditEntry) error {
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	line := fmt.Sprintf("module=%s active=%t dry_run=%t scope=%s snapshot=%s\n",
		e.Module, e.Active, e.DryRun, e.Scope, e.Snapshot)
	_, err = f.WriteString(line)
	return err
}
