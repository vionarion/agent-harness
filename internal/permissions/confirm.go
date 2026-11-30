package permissions

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Confirmer asks the user to approve an action and reports their decision.
type Confirmer func(action string) bool

// StdConfirmer returns a Confirmer that prompts on w and reads a y/n answer
// from r. r is taken as a *bufio.Reader (rather than wrapping its own) so a
// caller that also reads other input from the same underlying stream, such
// as a REPL reading stdin, can share one reader and avoid losing buffered
// bytes to two independent readers on the same file descriptor. Anything
// other than "y" or "yes" (case-insensitive) is treated as a decline.
func StdConfirmer(r *bufio.Reader, w io.Writer) Confirmer {
	return func(action string) bool {
		fmt.Fprintf(w, "allow %q? [y/N] ", action)
		line, _ := r.ReadString(byte(10))
		line = strings.TrimSpace(strings.ToLower(line))
		return line == "y" || line == "yes"
	}
}

// AlwaysAllow returns a Confirmer that approves every action without
// asking, for a --yes flag. It does not bypass the deny-list: Check still
// calls policy.Decide first.
func AlwaysAllow() Confirmer {
	return func(string) bool { return true }
}

// Check applies policy to action. A Deny decision is refused outright; an
// Allow decision proceeds without asking; an Ask decision proceeds only if
// confirm approves it (a nil confirm always declines). It returns nil if
// the action may proceed, or an error explaining why it was refused.
func Check(policy Policy, confirm Confirmer, action string) error {
	switch policy.Decide(action) {
	case Deny:
		return fmt.Errorf("denied by policy: %s", action)
	case Allow:
		return nil
	default:
		if confirm != nil && confirm(action) {
			return nil
		}
		return fmt.Errorf("not approved: %s", action)
	}
}
