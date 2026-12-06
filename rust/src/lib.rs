//! Whether a person is at the Claude Code session a hook runs for: the Go package
//! `forgejo.romaine.life/ordos/attend` in Rust (ATT-145). claude-pane and tmux-strip both ask
//! it, so they can't disagree about a session.
//!
//! Claude Code marks an interactive session `CLAUDE_CODE_SESSION_ATTENDED=1` and every
//! `claude -p` run 0. at-claude runs `claude -p` for the person at its window and names the
//! session it runs there on the window's pane, [`WINDOW_SESSION_OPTION`], before claude starts
//! (ATC-49). A `claude -p` started by one of that session's tool calls runs in the same pane
//! but has its own session id, so nobody is at it. A run Claude Code didn't mark is neither
//! attended nor unattended.
//!
//! The window's session is read from the caller's pane, which the world answers (ordos,
//! language-and-tools 3: tools read no environment for a world fact); the caller, which
//! already speaks to its world, passes it in. "" is a pane no at-claude window names a
//! session on.

/// The pane option at-claude sets on its window's pane, before it starts claude, to the
/// Claude session it runs there.
pub const WINDOW_SESSION_OPTION: &str = "@at-claude-session";

/// The variable Claude Code marks a session with.
const MARK: &str = "CLAUDE_CODE_SESSION_ATTENDED";

/// A session a person is at; `window_session` is the caller pane's [`WINDOW_SESSION_OPTION`].
pub fn attended(session_id: &str, window_session: &str, getenv: impl Fn(&str) -> String) -> bool {
    match getenv(MARK).as_str() {
        "1" => true,
        "0" => at_claude(session_id, window_session),
        _ => false,
    }
}

/// A session Claude Code marks as having nobody at it, at-claude's own excepted.
pub fn unattended(session_id: &str, window_session: &str, getenv: impl Fn(&str) -> String) -> bool {
    getenv(MARK) == "0" && !at_claude(session_id, window_session)
}

fn at_claude(session_id: &str, window_session: &str) -> bool {
    !session_id.is_empty() && session_id == window_session
}

#[cfg(test)]
mod tests {
    use super::*;

    /// The Go's TestSessions.
    #[test]
    fn sessions() {
        const WINDOW: &str = "97ed869e-0667-4b4e-ab8e-d898b5e15d3e";
        const CHILD: &str = "3b480464-1060-4b45-9f35-17af91242019";
        for (name, marked, window, id, att, unatt) in [
            (
                "an interactive Claude Code session",
                "1",
                "",
                CHILD,
                true,
                false,
            ),
            ("at-claude's own session", "0", WINDOW, WINDOW, true, false),
            (
                "claude -p from a tool call in an at-claude session",
                "0",
                WINDOW,
                CHILD,
                false,
                true,
            ),
            (
                "claude -p from a tool call in Claude Code (no at-claude window's pane)",
                "0",
                "",
                CHILD,
                false,
                true,
            ),
            ("claude -p with no session id", "0", WINDOW, "", false, true),
            (
                "a run Claude Code didn't mark",
                "",
                WINDOW,
                WINDOW,
                false,
                false,
            ),
        ] {
            let env = |n: &str| {
                if n == MARK {
                    marked.to_string()
                } else {
                    String::new()
                }
            };
            assert_eq!(attended(id, window, env), att, "{name}: attended");
            assert_eq!(unattended(id, window, env), unatt, "{name}: unattended");
        }
    }
}
