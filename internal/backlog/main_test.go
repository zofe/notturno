package backlog

import (
	"os"
	"testing"
)

// The tests run the same whoever launches them: an agent in a run has NOTTURNO_SIDE and NOTTURNO_ONLY in its
// environment (internal/backlog/hand.go), which would make the goal commands refuse the tests' own goals (found on
// 31 Dec 2026, in the first real run on handed goals). A test that is about them sets them itself.
func TestMain(m *testing.M) {
	os.Unsetenv("NOTTURNO_SIDE")
	os.Unsetenv("NOTTURNO_ONLY")
	os.Exit(m.Run())
}
