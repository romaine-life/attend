// Whether a person is at the Claude Code session a hook runs for. claude-pane and strip both ask
// it, so they can't disagree about a session.
//
// Claude Code marks an interactive session CLAUDE_CODE_SESSION_ATTENDED=1 and every `claude -p`
// run 0. claude-harness runs `claude -p` for the person at its window and names the session it runs
// there on the window's pane, ATTEND_WINDOW_SESSION_OPTION, before claude starts (ATC-49). A
// `claude -p` started by one of that session's tool calls runs in the same pane but has its own
// session id, so nobody is at it. A run Claude Code didn't mark is neither attended nor
// unattended.
//
// The window's session is read from the caller's pane, which the world answers (tools read no
// environment for a world fact); the caller, which already speaks to its world, passes it in. An
// empty window_session is a pane no claude-harness window names a session on.
#ifndef ATTEND_H
#define ATTEND_H

#include "base.h"

// The pane option claude-harness sets on its window's pane, before it starts claude, to the Claude
// session it runs there.
#define ATTEND_WINDOW_SESSION_OPTION "@claude-harness-session"

// The variable Claude Code marks a session with.
#define ATTEND_MARK "CLAUDE_CODE_SESSION_ATTENDED"

// How attend reads the environment: the value of the variable called name, or an empty str when
// it isn't set. The bytes are the caller's, and need only last until the call that asked
// returns. ctx is the caller's own, passed back as it was given.
typedef str attend_getenv(void *ctx, str name);

// A session a person is at; window_session is the caller pane's ATTEND_WINDOW_SESSION_OPTION.
bool attend_attended(str session_id, str window_session, attend_getenv *env, void *ctx);

// A session Claude Code marks as having nobody at it, claude-harness's own excepted.
bool attend_unattended(str session_id, str window_session, attend_getenv *env, void *ctx);

#endif
