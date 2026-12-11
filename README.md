# attend

> A library of [ix](https://forgejo.romaine.life/ix/ix), the world: ix is its first consumer,
> and what ix needs decides a change here.

Says whether a person is at the Claude Code session a hook runs for. claude-pane and strip both
ask it, so they can't disagree about a session.

Claude Code marks an interactive session `CLAUDE_CODE_SESSION_ATTENDED=1` and every `claude -p`
run 0. claude-harness runs `claude -p` for the person at its window and names the session it runs on
the window's pane, `@claude-harness-session`, before claude starts
([ATC-49](https://openproject.home.romaine.life/wp/ATC-49)). A `claude -p` started by one of that
session's tool calls runs in the same pane but has its own session id, so nobody is at it. A run
Claude Code didn't mark is neither attended nor unattended. The caller reads the option from its
own pane, which its world answers (tools read no environment for a world fact), and passes it in.

A component of the ix world, in C ([ORD-168](https://openproject.home.romaine.life/wp/ORD-168),
ORD-129). The Rust it was ported from is in this repository's history up to `1aece98` (v0.1.7),
and the Go package before it at v0.1.2. It was agent-tools' `attend` package until shared packages got
repositories of their own ([AGT-85](https://openproject.home.romaine.life/wp/AGT-85),
[AHT-258](https://openproject.home.romaine.life/wp/AHT-258)).

## Using it

```c
#include "attend.h"

// The environment as the caller reads it: the variable's value, or an empty str when unset.
static str env_var(void *ctx, str name) { ... }

// window_session: the caller pane's ATTEND_WINDOW_SESSION_OPTION, asked of the world.
if (attend_attended(session_id, window_session, env_var, ctx)) { ... }
```

| Call | Says |
| --- | --- |
| `attend_attended(session_id, window_session, env, ctx)` | A person is at the session: Claude Code marked it 1, or marked it 0 and it is the session claude-harness's window names |
| `attend_unattended(session_id, window_session, env, ctx)` | Claude Code marked it 0 and it isn't claude-harness's window's session |
| `ATTEND_WINDOW_SESSION_OPTION` | `@claude-harness-session`, the pane option claude-harness sets |
| `ATTEND_MARK` | `CLAUDE_CODE_SESSION_ATTENDED`, the variable Claude Code marks a session with |

The environment is read through the caller's `env` (an `attend_getenv`), as the Rust took a
`getenv` closure: the caller decides where the environment comes from, and a test hands in its
own. Strings are base's `str`; nothing is allocated.

- **Its prefix is `attend_`** (`ATTEND_` for macros), in the `prefix` file the house checker reads.
- **It uses ix/base** (the `uses` file): `str` and `str_eq`.

## Testing

With Ammon and its pinned toolchain (romaine-life/ammon), beside a checkout of ix/base:

    ammon . --name attend --with base=<ix/base checkout>

`test/attend_test.c` is the Rust's test (the Go's TestSessions): each kind of session, attended
and unattended.

## How it ships

As a component of the world: every pull request runs the C suite (pipeline-templates
`suites/c`, topic `ci-c`): the build and tests under ASan and UBSan on Windows and Linux,
LeakSanitizer and ThreadSanitizer on Linux, clang-tidy and the house checker. It ships inside
ix.exe once the world is born (kb c-world-birth-playbook), not as a release of its own.
