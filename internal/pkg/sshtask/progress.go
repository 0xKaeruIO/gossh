package sshtask

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/windvalley/gossh/pkg/batchssh"
	"github.com/windvalley/gossh/pkg/log"
)

const (
	progressInterval = 300 * time.Millisecond

	// rateSmoothing is the weight of the latest sample in the transfer rate.
	rateSmoothing = 0.3
)

type fileProgress struct {
	name string
	size int64
	done int64
}

// transferProgress implements batchssh.Progress, and shows the overall
// progress of the file transfers of all the hosts in the status line.
type transferProgress struct {
	mu sync.Mutex

	name       string
	total      int64
	done       int64
	hostsTotal int
	hostsDone  int
	current    map[string]*fileProgress

	start    time.Time
	lastDone int64
	lastTime time.Time
	rate     float64

	stopOnce sync.Once
	stop     chan struct{}
	stopped  chan struct{}
}

func newTransferProgress(name string) *transferProgress {
	return &transferProgress{
		name:    name,
		current: make(map[string]*fileProgress),
		stop:    make(chan struct{}),
		stopped: make(chan struct{}),
	}
}

// StartFile implements batchssh.Progress.
func (p *transferProgress) StartFile(host, name string, size int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.current[host] = &fileProgress{name: name, size: size}
}

// Transferred implements batchssh.Progress.
func (p *transferProgress) Transferred(host string, n int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.done += n

	if f := p.current[host]; f != nil {
		f.done += n
	}
}

func (p *transferProgress) hostDone(host string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.hostsDone++
	delete(p.current, host)
}

// run refreshes the status line until finish is called. total is the total
// bytes of all the hosts, 0 if unknown.
func (p *transferProgress) run(hostsTotal int, total int64) {
	p.mu.Lock()
	p.hostsTotal = hostsTotal
	p.total = total
	p.start = time.Now()
	p.lastTime = p.start
	p.mu.Unlock()

	go func() {
		defer close(p.stopped)

		ticker := time.NewTicker(progressInterval)
		defer ticker.Stop()

		for {
			select {
			case <-p.stop:
				return
			case <-ticker.C:
				log.SetStatus(p.render())
			}
		}
	}()
}

// finish stops refreshing and clears the status line. It is idempotent.
func (p *transferProgress) finish() {
	p.stopOnce.Do(func() {
		close(p.stop)

		p.mu.Lock()
		started := !p.start.IsZero()
		p.mu.Unlock()

		if started {
			<-p.stopped
		}

		log.ClearStatus()
	})
}

func (p *transferProgress) render() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	if dt := now.Sub(p.lastTime).Seconds(); dt > 0 {
		sample := float64(p.done-p.lastDone) / dt
		if p.lastDone == 0 && p.rate == 0 {
			p.rate = sample
		} else {
			p.rate = rateSmoothing*sample + (1-rateSmoothing)*p.rate
		}

		p.lastDone = p.done
		p.lastTime = now
	}

	parts := []string{
		fmt.Sprintf("[%s] hosts %d/%d", p.name, p.hostsDone, p.hostsTotal),
	}

	if p.total > 0 {
		parts = append(parts, fmt.Sprintf("%s/%s %s",
			formatBytes(p.done), formatBytes(p.total), formatPercent(p.done, p.total)))
	} else {
		parts = append(parts, formatBytes(p.done))
	}

	parts = append(parts,
		formatBytes(int64(p.rate))+"/s",
		now.Sub(p.start).Truncate(time.Second).String(),
	)

	switch len(p.current) {
	case 0:
	case 1:
		for host, f := range p.current {
			current := host + ": " + f.name
			if f.size > 0 {
				current += " " + formatPercent(f.done, f.size)
			}

			parts = append(parts, current)
		}
	default:
		parts = append(parts, fmt.Sprintf("%d hosts transferring", len(p.current)))
	}

	return strings.Join(parts, " | ")
}

func formatPercent(done, total int64) string {
	return fmt.Sprintf("%.1f%%", float64(done)*100/float64(total))
}

func formatBytes(n int64) string {
	const unit = 1024

	if n < unit {
		return fmt.Sprintf("%dB", n)
	}

	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f%ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// localFilesSize returns the total size of the local files and dirs.
func localFilesSize(files []string) int64 {
	var total int64

	for _, f := range files {
		_ = filepath.WalkDir(f, func(_ string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}

			if info, err := d.Info(); err == nil {
				total += info.Size()
			}

			return nil
		})
	}

	return total
}

// Make sure transferProgress implements batchssh.Progress.
var _ batchssh.Progress = (*transferProgress)(nil)
