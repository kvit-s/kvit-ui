package testlist

import (
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// register is the file that lists the test programs running or waiting on this machine.
// After a line of headings it has a line of lineSize bytes for each, padded with spaces.
// Whoever put a program there holds a kernel lock on the first byte of its line for as
// long as they have the file open, so a line without a lock is free, whatever it says.
// Process numbers would not do for that: agents run in sandboxes with process numbers of
// their own.
type register struct {
	file *os.File
	line int64
	// out is the line as it is written, and buf the whole file as it was last read.
	out, buf []byte
	// known has the program last read from each line, so that reading a line again takes
	// no memory, and list is what others returns.
	known []program
	list  []program
}

const (
	lineSize = 1024
	// deciding is the byte whose lock is held while it is decided whether a program may
	// start, far beyond the lines.
	deciding = math.MaxInt64 - 1
	// lockWait is how long the lock is waited for. The one that holds it may have been
	// stopped with Ctrl+Z, and two programs that start at once do less harm than none.
	lockWait = 10 * time.Second
	headings = "needs\tholds\tcame\tstarted\tnoted\tstays\tgroup\ttests"
)

// Linux's commands for locks that belong to an open file rather than to a process
// (fcntl_locking(2)), which the syscall package does not name.
const (
	getLock = 36 // F_OFD_GETLK
	setLock = 37 // F_OFD_SETLK
)

func openRegister(folder string) (*register, error) {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(folder, "programs"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	g := &register{file: file, buf: make([]byte, 64*lineSize)}
	defer g.lock()()
	g.out = append(g.out, headings...)
	err = g.write()
	for taken := false; err == nil && !taken; {
		g.line++
		taken, err = g.tryLock(g.line * lineSize)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return g, nil
}

// tryLock takes the lock on one byte, and reports false when another has it.
func (g *register) tryLock(at int64) (bool, error) {
	err := g.fcntl(setLock, &syscall.Flock_t{Type: syscall.F_WRLCK, Whence: io.SeekStart, Start: at, Len: 1})
	if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EACCES) {
		return false, nil
	}
	return err == nil, err
}

// isLocked reports whether another holds the lock on a byte.
func (g *register) isLocked(at int64) bool {
	lock := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: io.SeekStart, Start: at, Len: 1}
	return g.fcntl(getLock, &lock) == nil && lock.Type != syscall.F_UNLCK
}

func (g *register) fcntl(command int, lock *syscall.Flock_t) error {
	for {
		err := syscall.FcntlFlock(g.file.Fd(), command, lock)
		if err != syscall.EINTR {
			return err
		}
	}
}

// lock keeps the others from deciding until the function it returns is called.
func (g *register) lock() (unlock func()) {
	for until := time.Now().Add(lockWait); time.Now().Before(until); time.Sleep(5 * time.Millisecond) {
		if taken, err := g.tryLock(deciding); taken {
			return func() {
				_ = g.fcntl(setLock, &syscall.Flock_t{Type: syscall.F_UNLCK, Whence: io.SeekStart, Start: deciding, Len: 1})
			}
		} else if err != nil {
			break
		}
	}
	return func() {}
}

// note writes what the program is doing into its line.
func (g *register) note(p program) error {
	g.out = g.out[:0]
	for _, n := range [...]int64{p.Needs, p.Holds, p.Came, p.Started, p.Noted} {
		g.out = append(strconv.AppendInt(g.out, n, 10), '\t')
	}
	g.out = append(strconv.AppendBool(g.out, p.Stays), '\t')
	g.out = append(append(g.out, p.Group...), '\t')
	if len(g.out) >= lineSize {
		return errors.New("the name of the memory group is too long")
	}
	// The name is only for a reader of the file, and a long one is cut.
	g.out = append(g.out, p.Tests[:min(len(p.Tests), lineSize-1-len(g.out))]...)
	return g.write()
}

// write writes out as the program's line, with spaces up to its end.
func (g *register) write() error {
	for len(g.out) < lineSize-1 {
		g.out = append(g.out, ' ')
	}
	g.out = append(g.out, '\n')
	_, err := g.file.WriteAt(g.out, g.line*lineSize)
	return err
}

// others are the other programs on the list, until it is called again.
func (g *register) others() []program {
	n := 0
	for {
		n = readAt(g.file, g.buf)
		if n < len(g.buf) {
			break
		}
		g.buf = make([]byte, 2*len(g.buf))
	}
	g.list = g.list[:0]
	for line := int64(1); (line+1)*lineSize <= int64(n); line++ {
		if line >= int64(len(g.known)) {
			g.known = append(g.known, make([]program, line+1-int64(len(g.known)))...)
		}
		if line == g.line || !g.known[line].parse(g.buf[line*lineSize:(line+1)*lineSize]) || !g.isLocked(line*lineSize) {
			continue
		}
		g.list = append(g.list, g.known[line])
	}
	return g.list
}

// parse reads a line of the register, and reports false for an empty one.
func (p *program) parse(line []byte) bool {
	line = bytes.TrimRight(line, " \n")
	if len(line) == 0 {
		return false
	}
	next := func() []byte {
		end := bytes.IndexByte(line, '\t')
		if end < 0 {
			end = len(line)
		}
		field := line[:end]
		line = line[min(end+1, len(line)):]
		return field
	}
	for _, n := range [...]*int64{&p.Needs, &p.Holds, &p.Came, &p.Started, &p.Noted} {
		*n, _ = number(next())
	}
	p.Stays = string(next()) == "true"
	for _, s := range [...]*string{&p.Group, &p.Tests} {
		if field := next(); string(field) != *s {
			*s = string(field)
		}
	}
	return true
}

// close empties the line and gives it up.
func (g *register) close() {
	g.out = g.out[:0]
	_ = g.write()
	_ = g.file.Close()
}
