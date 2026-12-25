package kvitui

import (
	"time"
	"weak"

	"github.com/richardwilkes/unison"
)

// Later runs do with p after a while, on the interface's thread, unless p has
// been let go of by then. It is for a task that waits seconds, such as one
// that says again every minute how old a figure is, and is called like
//
//	kvitui.Later(d, time.Minute, func(d *Dialog) { d.sayAges() })
//
// unison keeps a task given to unison.InvokeTaskAfter until it runs, though
// the window it was asked for is long gone, so a task that waits seconds and
// held its component would hold the window and the whole interface with it,
// fonts included. While p is in use its window holds it, and do runs as it
// would from unison.InvokeTaskAfter. A closed window may be in memory for a
// while yet, so do still asks whether there is anything left to do.
//
// do takes p as its argument and must not reach it, or anything that holds
// it, in any other way.
func Later[T any](p *T, wait time.Duration, do func(p *T)) {
	held := weak.Make(p)
	unison.InvokeTaskAfter(func() {
		if p := held.Value(); p != nil {
			do(p)
		}
	}, wait)
}
