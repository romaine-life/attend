package attend

import "testing"

func TestSessions(t *testing.T) {
	const window, child = "97ed869e-0667-4b4e-ab8e-d898b5e15d3e", "3b480464-1060-4b45-9f35-17af91242019"
	for _, c := range []struct {
		name                 string
		marked, atClaude, id string
		attended, unattended bool
	}{
		{"an interactive Claude Code session", "1", "", child, true, false},
		{"at-claude's own session", "0", window, window, true, false},
		{"claude -p from a tool call in an at-claude session", "0", window, child, false, true},
		{"claude -p from a tool call in Claude Code", "0", "", child, false, true},
		{"claude -p with no session id", "0", window, "", false, true},
		{"a run Claude Code didn't mark", "", window, window, false, false},
	} {
		env := func(name string) string {
			switch name {
			case "CLAUDE_CODE_SESSION_ATTENDED":
				return c.marked
			case "AT_CLAUDE_SESSION":
				return c.atClaude
			}
			return ""
		}
		if got := Attended(c.id, env); got != c.attended {
			t.Errorf("%s: Attended %v, want %v", c.name, got, c.attended)
		}
		if got := Unattended(c.id, env); got != c.unattended {
			t.Errorf("%s: Unattended %v, want %v", c.name, got, c.unattended)
		}
	}
}
