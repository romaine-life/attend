// The Rust's test, carried over (the Go's TestSessions) onto Ammon's test harness: each kind of
// session, attended and unattended, by the mark Claude Code sets and the session the window's pane
// names.
#include "attend.h"

#include <ammon_test.h>

// The environment a case runs in: the mark alone.
struct env {
    str marked;
};

static str env_get(void *ctx, str name) {
    const struct env *e = ctx;
    return str_eq(name, STR(ATTEND_MARK)) ? e->marked : STR("");
}

#define WINDOW "97ed869e-0667-4b4e-ab8e-d898b5e15d3e"
#define SPAWNED "3b480464-1060-4b45-9f35-17af91242019"

struct session_case {
    const char *name;
    str marked;
    str window;
    str id;
    bool attended;
    bool unattended;
};

TEST(sessions) {
    const struct session_case cases[] = {
        {"an interactive Claude Code session", STR("1"), STR(""), STR(SPAWNED), true, false},
        {"claude-harness's own session", STR("0"), STR(WINDOW), STR(WINDOW), true, false},
        {"claude -p from a tool call in a claude-harness session", STR("0"), STR(WINDOW), STR(SPAWNED), false, true},
        {"claude -p from a tool call in Claude Code (no claude-harness window's pane)", STR("0"), STR(""), STR(SPAWNED),
         false, true},
        {"claude -p with no session id", STR("0"), STR(WINDOW), STR(""), false, true},
        {"a run Claude Code didn't mark", STR(""), STR(WINDOW), STR(WINDOW), false, false},
        // Only 1 and 0 are marks; anything else is a run Claude Code didn't mark.
        {"a mark that is neither 1 nor 0", STR("yes"), STR(WINDOW), STR(WINDOW), false, false},
    };
    for (size_t i = 0; i < sizeof cases / sizeof cases[0]; i++) {
        const struct session_case *c = &cases[i];
        struct env e = {c->marked};
        bool attended = attend_attended(c->id, c->window, env_get, &e);
        bool unattended = attend_unattended(c->id, c->window, env_get, &e);
        EXPECT_EQ(attended, c->attended);
        EXPECT_EQ(unattended, c->unattended);
        if (attended != c->attended || unattended != c->unattended) {
            printf("    in the case: %s\n", c->name);
            fflush(stdout);
        }
    }
}
