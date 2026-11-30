// Package permissions decides whether a dangerous action (a shell command,
// a file write) may proceed: outright denied, outright allowed, or left for
// the user to approve interactively.
package permissions

import "regexp"

// Decision is the outcome of checking an action against a Policy.
type Decision int

const (
	Ask Decision = iota
	Allow
	Deny
)

// Policy holds the user-configurable allow/deny patterns. Patterns are
// regular expressions matched against the action string (e.g. the full
// shell command, or "write_file: path"). A small built-in deny-list is
// always checked first and cannot be overridden by Allow.
type Policy struct {
	Allow []string
	Deny  []string
}

// builtinDeny blocks commands that are almost never intended and hard to
// undo: wiping the root filesystem, formatting or overwriting a block
// device, a shell fork bomb, and piping a remote script straight into a
// shell.
var builtinDeny = []*regexp.Regexp{
	regexp.MustCompile(`rm\s+(-\w+\s+)*-[a-zA-Z]*r[a-zA-Z]*f[a-zA-Z]*(\s+-\w+)*\s+/(\s|$)`),
	regexp.MustCompile(`rm\s+(-\w+\s+)*-[a-zA-Z]*f[a-zA-Z]*r[a-zA-Z]*(\s+-\w+)*\s+/(\s|$)`),
	regexp.MustCompile(`rm\s+.*-[a-zA-Z]*r[a-zA-Z]*\s+.*/\*`),
	regexp.MustCompile(`\bmkfs(\.\w+)?\b`),
	regexp.MustCompile(`\bdd\b[^|;&]*\bof=/dev/`),
	regexp.MustCompile(`:\(\)\s*\{\s*:\s*\|\s*:\s*&?\s*\}\s*;\s*:`),
	regexp.MustCompile(`\b(curl|wget)\b[^|]*\|\s*(sudo\s+)?(sh|bash|zsh)\b`),
}

// Decide checks action against the built-in deny-list, then policy.Deny,
// then policy.Allow, returning the first match. It defaults to Ask.
func (p Policy) Decide(action string) Decision {
	for _, re := range builtinDeny {
		if re.MatchString(action) {
			return Deny
		}
	}
	for _, pat := range p.Deny {
		if matches(pat, action) {
			return Deny
		}
	}
	for _, pat := range p.Allow {
		if matches(pat, action) {
			return Allow
		}
	}
	return Ask
}

func matches(pattern, action string) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(action)
}
