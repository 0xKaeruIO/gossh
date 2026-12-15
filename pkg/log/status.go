package log

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

const (
	clearLine          = "\r\x1b[K"
	defaultStatusWidth = 80
)

var ansiEscapeRegex = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

var (
	// outMu serializes all the outputs, so that the lines of concurrent
	// writers are not interleaved and the status line stays at the bottom.
	outMu      sync.Mutex
	statusLine string
	statusOut  io.Writer = os.Stderr
)

// SetStatus shows a transient status line at the bottom of the terminal, which
// is kept below the messages printed afterwards. An empty string clears it.
func SetStatus(s string) {
	if s != "" {
		s = fitStatusWidth(s)
	}

	outMu.Lock()
	defer outMu.Unlock()

	if statusLine != "" {
		fmt.Fprint(statusOut, clearLine)
	}

	statusLine = s

	if s != "" {
		fmt.Fprint(statusOut, s)
	}
}

// ClearStatus removes the status line.
func ClearStatus() {
	SetStatus("")
}

// StreamLine prints a line of the realtime output of a host to the screen.
func StreamLine(host, line string) {
	write(std.Screen, host+" | "+line)
}

// write prints a message while keeping the status line at the bottom.
func write(w io.Writer, s string) {
	outMu.Lock()
	defer outMu.Unlock()

	if statusLine != "" {
		fmt.Fprint(statusOut, clearLine)
	}

	fmt.Fprintln(w, s)

	if statusLine != "" {
		fmt.Fprint(statusOut, statusLine)
	}
}

// fitStatusWidth strips the escape sequences and truncates the status line to
// the terminal width, because a wrapped line can not be cleared by '\r'.
func fitStatusWidth(s string) string {
	width, _, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || width <= 0 {
		width = defaultStatusWidth
	}

	return runewidth.Truncate(ansiEscapeRegex.ReplaceAllString(s, ""), width-1, "…")
}
