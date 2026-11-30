// Package attend says whether a person is at the Claude Code session a hook runs for.
// claude-pane and tmux-strip both ask it, so they can't disagree about a session.
//
// Claude Code marks an interactive session CLAUDE_CODE_SESSION_ATTENDED=1 and every
// `claude -p` run 0. at-claude runs `claude -p` for the person at its window and names the
// session it runs in AT_CLAUDE_SESSION (ATC-49). A `claude -p` started by one of that
// session's tool calls inherits AT_CLAUDE_SESSION but has its own session id, so nobody
// is at it. A run Claude Code didn't mark is neither attended nor unattended.
package attend

// Attended reports a session a person is at.
func Attended(sessionID string, getenv func(string) string) bool {
	switch getenv("CLAUDE_CODE_SESSION_ATTENDED") {
	case "1":
		return true
	case "0":
		return atClaude(sessionID, getenv)
	}
	return false
}

// Unattended reports a session Claude Code marks as having nobody at it, at-claude's
// own excepted.
func Unattended(sessionID string, getenv func(string) string) bool {
	return getenv("CLAUDE_CODE_SESSION_ATTENDED") == "0" && !atClaude(sessionID, getenv)
}

func atClaude(sessionID string, getenv func(string) string) bool {
	return sessionID != "" && sessionID == getenv("AT_CLAUDE_SESSION")
}
