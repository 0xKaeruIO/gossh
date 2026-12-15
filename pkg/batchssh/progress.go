package batchssh

import (
	"io"
)

// UnknownSize is the size of a transfer step whose size is unknown, such as
// zipping files on the target host.
const UnknownSize int64 = -1

// Progress receives the progress of the file transfers. The implementation
// must be safe for concurrent use.
type Progress interface {
	// StartFile is called when a host starts to transfer a file, size is
	// UnknownSize if not known.
	StartFile(host, name string, size int64)

	// Transferred is called with the number of bytes a host just transferred.
	Transferred(host string, n int64)
}

// startStep reports a transfer step without bytes to count.
func (c *Client) startStep(host, name string) {
	if c.Progress != nil {
		c.Progress.StartFile(host, name, UnknownSize)
	}
}

// trackReader reports the bytes read from r as transferred.
func (c *Client) trackReader(r io.Reader, host, name string, size int64) io.Reader {
	if c.Progress == nil {
		return r
	}

	c.Progress.StartFile(host, name, size)

	return &progressReader{r: r, host: host, size: size, progress: c.Progress}
}

// trackWriter reports the bytes written to w as transferred.
func (c *Client) trackWriter(w io.Writer, host, name string, size int64) io.Writer {
	if c.Progress == nil {
		return w
	}

	c.Progress.StartFile(host, name, size)

	return &progressWriter{w: w, host: host, progress: c.Progress}
}

type progressReader struct {
	r        io.Reader
	host     string
	size     int64
	progress Progress
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.progress.Transferred(p.host, int64(n))

	return n, err
}

// Size lets sftp.File.ReadFrom know the size, so that it keeps using
// concurrent writes.
func (p *progressReader) Size() int64 {
	return p.size
}

type progressWriter struct {
	w        io.Writer
	host     string
	progress Progress
}

func (p *progressWriter) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	p.progress.Transferred(p.host, int64(n))

	return n, err
}
