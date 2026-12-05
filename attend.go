// Package attend says whether a person is at the Claude Code session a hook runs for.
// claude-pane and tmux-strip both ask it, so they can't disagree about a session.
//
// Claude Code marks an interactive session CLAUDE_CODE_SESSION_ATTENDED=1 and every
// `claude -p` run 0. at-claude runs `claude -p` for the person at its window and names the
// session it runs there on the window's pane, WindowSessionOption, before claude starts
// (ATC-49). A `claude -p` started by one of that session's tool calls runs in the same pane
// but has its own session id, so nobody is at it. A run Claude Code didn't mark is neither
// attended nor unattended.
//
// The window's session is read from the caller's pane, which the world answers (ordos,
// language-and-tools 3: tools read no environment for a world fact); the caller, which
// already speaks to its world, passes it in. "" is a pane no at-claude window names a
// session on.
package attend

// WindowSessionOption is the pane option at-claude sets on its window's pane, before it
// starts claude, to the Claude session it runs there.
const WindowSessionOption = "@at-claude-session"

// Attended reports a session a person is at; windowSession is the caller pane's
// WindowSessionOption.
func Attended(sessionID, windowSession string, getenv func(string) string) bool {
	switch getenv("CLAUDE_CODE_SESSION_ATTENDED") {
	case "1":
		return true
	case "0":
		return atClaude(sessionID, windowSession)
	}
	return false
}

// Unattended reports a session Claude Code marks as having nobody at it, at-claude's
// own excepted.
func Unattended(sessionID, windowSession string, getenv func(string) string) bool {
	return getenv("CLAUDE_CODE_SESSION_ATTENDED") == "0" && !atClaude(sessionID, windowSession)
}

func atClaude(sessionID, windowSession string) bool {
	return sessionID != "" && sessionID == windowSession
}
