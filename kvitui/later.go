package kvitui

import (
	"time"
	"weak"

	"github.com/richardwilkes/unison"
)

// later runs do with p after a while, on the interface's thread, unless p has
// been let go of by then. unison keeps a waiting task until it runs, though
// the window it was asked for is long gone, so a task that waits seconds and
// held its component would hold the window and the whole interface with it,
// fonts included. While p is in use its window holds it, and do runs as it
// would from unison.InvokeTaskAfter.
//
// do takes p as its argument and must not reach it, or anything that holds
// it, in any other way.
func later[T any](p *T, wait time.Duration, do func(p *T)) {
	held := weak.Make(p)
	unison.InvokeTaskAfter(func() {
		if p := held.Value(); p != nil {
			do(p)
		}
	}, wait)
}
