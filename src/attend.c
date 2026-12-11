// Whether a person is at the Claude Code session a hook runs for (attend.h).
#include "attend.h"

static bool claude_harness(str session_id, str window_session) {
    return session_id.len > 0 && str_eq(session_id, window_session);
}

bool attend_attended(str session_id, str window_session, attend_getenv *env, void *ctx) {
    str mark = env(ctx, STR(ATTEND_MARK));
    if (str_eq(mark, STR("1"))) {
        return true;
    }
    if (str_eq(mark, STR("0"))) {
        return claude_harness(session_id, window_session);
    }
    return false;
}

bool attend_unattended(str session_id, str window_session, attend_getenv *env, void *ctx) {
    return str_eq(env(ctx, STR(ATTEND_MARK)), STR("0")) && !claude_harness(session_id, window_session);
}
