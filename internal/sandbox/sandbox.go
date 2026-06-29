package sandbox

import (
	"os"
	"os/exec"
)

// Snapshot copies src -> dst using cp --reflink=auto (instant CoW on btrfs,
// normal copy elsewhere). dst must not already exist.
func Snapshot(src, dst string) error {
	cmd := exec.Command("cp", "--reflink=auto", "-a", src, dst)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// BwrapArgv builds a bubblewrap argv: toolkit read-only, workspace writable,
// each path in `mask` replaced by an empty tmpfs (secrets/SSH/project repos
// invisible to the scanner). The final command is appended.
func BwrapArgv(toolkitRO, workspaceRW string, mask []string, command []string) []string {
	argv := []string{
		"bwrap",
		"--ro-bind", toolkitRO, toolkitRO,
		"--bind", workspaceRW, workspaceRW,
		"--proc", "/proc",
		"--dev", "/dev",
		"--ro-bind", "/usr", "/usr",
		"--ro-bind", "/bin", "/bin",
		"--ro-bind", "/lib", "/lib",
		"--unshare-pid",
	}
	for _, m := range mask {
		argv = append(argv, "--tmpfs", m)
	}
	argv = append(argv, command...)
	return argv
}

// NetnsArgv builds the unshare prefix that runs a command in a fresh network
// namespace. Fail-closed: an empty host list returns nil (caller must abort the
// active run). The nft egress allowlist for `hosts` is applied by the caller via
// a setup script inside the namespace (see cmd wiring); the resolved hosts are
// carried for that step.
func NetnsArgv(hosts []string) []string {
	if len(hosts) == 0 {
		return nil
	}
	return []string{"unshare", "--net", "--"}
}
