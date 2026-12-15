package sshtask

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/windvalley/gossh/pkg/log"
)

var sudoPromptLineRegex = regexp.MustCompile(fmt.Sprintf(
	`^\[sudo\] password for %s:|^\[sudo\] %s 的密码：`,
	linuxUserRegex,
	linuxUserRegex,
))

// streamer prints the realtime output of the hosts line by line.
type streamer struct {
	mu      sync.Mutex
	streams map[string]*hostStream
}

func newStreamer() *streamer {
	return &streamer{streams: make(map[string]*hostStream)}
}

// write implements the output handler of batchssh.Client.
func (s *streamer) write(host string, data []byte) {
	s.mu.Lock()
	hs, ok := s.streams[host]
	if !ok {
		hs = &hostStream{host: host}
		s.streams[host] = hs
	}
	s.mu.Unlock()

	hs.write(data)
}

// finish flushes and removes the stream of the host, and reports whether the
// final output of the host is exactly what has been streamed, which means it
// need not be printed again.
func (s *streamer) finish(host, output string) bool {
	s.mu.Lock()
	hs := s.streams[host]
	delete(s.streams, host)
	s.mu.Unlock()

	if hs == nil {
		return false
	}

	return hs.finish(output)
}

// hostStream splits the output of a host into lines. The incomplete last line
// is shown in the status line, so that progress bars and prompts that do not
// end with a newline are visible too.
type hostStream struct {
	mu      sync.Mutex
	host    string
	pending []byte
	raw     []byte
}

func (h *hostStream) write(data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.raw = append(h.raw, data...)
	h.pending = append(h.pending, data...)

	for {
		i := bytes.IndexByte(h.pending, '\n')
		if i < 0 {
			break
		}

		h.emit(h.pending[:i])
		h.pending = h.pending[i+1:]
	}

	if partial := lastSegment(h.pending); partial != "" && !sudoPromptLineRegex.MatchString(partial) {
		log.SetStatus(h.host + " | " + partial)
	} else {
		log.ClearStatus()
	}
}

func (h *hostStream) finish(output string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.pending) > 0 {
		h.emit(h.pending)
		h.pending = nil
	}

	log.ClearStatus()

	return string(h.raw) == output
}

func (h *hostStream) emit(line []byte) {
	s := lastSegment(line)
	if sudoPromptLineRegex.MatchString(s) {
		return
	}

	log.StreamLine(h.host, s)
}

// lastSegment returns the text a terminal finally shows for the line, that is
// the part after the last carriage return, which progress bars use to redraw
// the line.
func lastSegment(line []byte) string {
	s := strings.TrimRight(string(line), "\r")
	if i := strings.LastIndexByte(s, '\r'); i >= 0 {
		s = s[i+1:]
	}

	return s
}
