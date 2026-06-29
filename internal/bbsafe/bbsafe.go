package bbsafe

import (
	"os"
	"path/filepath"
	"regexp"

	"aizen/internal/guard"
)

// safeProfileAssign matches exact assignment to "safe" (quoted or bare), not "safeguard" etc.
// safeProfileDefault matches the shell default form ${BB_RATE_PROFILE:-safe}.
var safeProfileAssign = regexp.MustCompile(`(?m)BB_RATE_PROFILE\s*=\s*(?:"safe"|'safe'|safe(?:[^a-zA-Z0-9_]|$))`)
var safeProfileDefault = regexp.MustCompile(`\$\{BB_RATE_PROFILE:-safe\}`)

// Check verifies the bb-toolkit's safety invariants are intact.
func Check(toolkit string) guard.Result {
	res := guard.Result{Name: "bb safe-check"}

	// 1. default rate profile must be "safe"
	common := filepath.Join(toolkit, "lib", "common.sh")
	if data, err := os.ReadFile(common); err != nil {
		res.Findings = append(res.Findings, guard.Finding{File: common, Detail: "lib/common.sh missing"})
	} else if !safeProfileAssign.Match(data) && !safeProfileDefault.Match(data) {
		res.Findings = append(res.Findings, guard.Finding{File: common, Detail: "BB_RATE_PROFILE default is not 'safe'"})
	}

	// 2. scope filter present
	if _, err := os.Stat(filepath.Join(toolkit, "lib", "scope_filter.py")); err != nil {
		res.Findings = append(res.Findings, guard.Finding{File: toolkit, Detail: "lib/scope_filter.py missing"})
	}
	// 3. quality gates present
	if _, err := os.Stat(filepath.Join(toolkit, "QUALITY_GATES.md")); err != nil {
		res.Findings = append(res.Findings, guard.Finding{File: toolkit, Detail: "QUALITY_GATES.md missing"})
	}

	if len(res.Findings) > 0 {
		res.Status = guard.FAIL
		res.Summary = "toolkit safety invariants weakened/missing"
	} else {
		res.Status = guard.OK
		res.Summary = "bb-toolkit safety machinery intact"
	}
	return res
}
