// The tests' one check: a failed ATTEND_CHECK prints where and why, and the test program exits 1.
#ifndef ATTEND_TEST_CHECK_H
#define ATTEND_TEST_CHECK_H

#include <stdio.h>

static int check_failures;

#define ATTEND_CHECK(condition, name)                                                                                  \
    do {                                                                                                               \
        if (!(condition)) {                                                                                            \
            fprintf(stderr, "%s:%d: %s: check (%s) failed\n", __FILE__, __LINE__, (name), #condition);                \
            check_failures++;                                                                                          \
        }                                                                                                              \
    } while (0)

static int check_end(const char *name) {
    if (check_failures > 0) {
        fprintf(stderr, "%s: %d check%s failed\n", name, check_failures, check_failures == 1 ? "" : "s");
        return 1;
    }
    printf("%s: passed\n", name);
    return 0;
}

#endif
