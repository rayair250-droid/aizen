package bb

// passive modules only read/enumerate; active modules send attack traffic.
var passive = map[string]bool{
	"subs": true, "urls": true, "tech": true, "takeover": true,
	"cloud": true, "ports": true, "screens": true, "linkfinder": true,
}

// IsActive reports whether a bb-toolkit module sends active/attack traffic.
// Unknown modules default to ACTIVE (fail-safe: require authorization).
func IsActive(module string) bool {
	return !passive[module]
}
