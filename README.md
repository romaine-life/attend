# attend

> A library of [ordos](https://forgejo.romaine.life/ordos/ordos): ordos is its first consumer,
> and what ordos needs decides a change here. Repositories outside ordos use it too, from
> `forgejo.romaine.life/ordos/attend`; what they need comes second.

Says whether a person is at the Claude Code session a hook runs for. claude-pane and tmux-strip
both ask it, so they can't disagree about a session.

Claude Code marks an interactive session `CLAUDE_CODE_SESSION_ATTENDED=1` and every `claude -p`
run 0. at-claude runs `claude -p` for the person at its window and names the session it runs on
the window's pane, `@at-claude-session` (`WindowSessionOption`), before claude starts
([ATC-49](https://openproject.home.romaine.life/wp/ATC-49)). A `claude -p` started by one of that
session's tool calls runs in the same pane but has its own session id, so nobody is at it. A run
Claude Code didn't mark is neither attended nor unattended. The caller reads the option from its
own pane, which its world answers (ordos: tools read no environment for a world fact), and passes
it in.

It was agent-tools' `attend` package until shared packages got repositories of their own
([AGT-85](https://openproject.home.romaine.life/wp/AGT-85),
[AHT-258](https://openproject.home.romaine.life/wp/AHT-258)).

## Using it

The crate `attend` in `rust/` ([ATT-145](https://openproject.home.romaine.life/wp/ATT-145)).
The Go package it was converted from went with [ORD-50](https://openproject.home.romaine.life/wp/ORD-50),
once no Go program imported it; v0.1.2 is the last tag with it.

```toml
attend = { git = "https://forgejo.romaine.life/ordos/attend", tag = "<this repo's newest tag>" }
```

```rust
// window_session: the caller pane's attend::WINDOW_SESSION_OPTION, asked of the world
if attend::attended(&session_id, &window_session, |k| std::env::var(k).unwrap_or_default()) { ... }
```

## Testing

`cargo test`. The comparison with the Go: `compare/` is the Go's recorder, a module of its own
that takes the Go package at v0.1.2. `CMP_DIR=<folder> go test ./...` there records the Go's
answers (200 cases), then `CMP_DIR=<folder> cargo test --test compare -- --nocapture` runs each
through the Rust and fails on any difference.

## Shipping

A library: the `release-module` topic tags each merge that changes the code, and a user takes
the crate by that tag.
