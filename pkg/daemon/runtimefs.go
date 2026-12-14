package daemon

import (
	"bytes"
	"io"
	"io/fs"
	"path"

	"github.com/jlrickert/cli-toolkit/toolkit"
)

// runtimeFS is a directory read through the runtime, as an fs.FS. Every
// Open reads the file again, so what is served is what is on disk now. It
// is used only in development, for the web interface's files.
type runtimeFS struct {
	rt   *toolkit.Runtime
	root string
}

func (f runtimeFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	full := path.Join(f.root, name)
	info, err := f.rt.Stat(full, true)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	if info.IsDir() {
		entries, err := f.rt.ReadDir(full)
		if err != nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: err}
		}
		return &runtimeDir{info: info, entries: entries}, nil
	}
	data, err := f.rt.ReadFile(full)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return &runtimeFile{info: info, Reader: bytes.NewReader(data)}, nil
}

// runtimeFile is a file's content as it was when it was opened. It can
// seek, which serving a file over HTTP needs.
type runtimeFile struct {
	info fs.FileInfo
	*bytes.Reader
}

func (f *runtimeFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *runtimeFile) Close() error               { return nil }

// runtimeDir is a directory's entries as they were when it was opened.
type runtimeDir struct {
	info    fs.FileInfo
	entries []fs.DirEntry
}

func (d *runtimeDir) Stat() (fs.FileInfo, error) { return d.info, nil }
func (d *runtimeDir) Close() error               { return nil }

func (d *runtimeDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.info.Name(), Err: fs.ErrInvalid}
}

func (d *runtimeDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 || n >= len(d.entries) {
		rest := d.entries
		d.entries = nil
		if n > 0 && len(rest) == 0 {
			return nil, io.EOF
		}
		return rest, nil
	}
	head := d.entries[:n]
	d.entries = d.entries[n:]
	return head, nil
}
