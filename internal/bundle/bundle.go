// Package bundle reads the gzipped files that go:embed stores, one per entry, and keeps the
// decompressed bytes of the entries that were read.
package bundle

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
)

// maxEntry bounds one decompressed entry; the largest is a country's GeoJSON.
const maxEntry = 16 << 20

// Files is a directory of gzipped entries. The zero value is not usable: call New.
type Files struct {
	fsys fs.FS
	dir  string

	mu    sync.Mutex
	names []string
	index map[string]int
	data  [][]byte
}

// New returns the entries of dir, each a *.gz file in fsys, by name without the suffix.
func New(fsys fs.FS, dir string) *Files {
	return &Files{fsys: fsys, dir: dir}
}

// Names returns the entry names in order.
func (f *Files) Names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.load()
	return f.names
}

// Open returns the decompressed content of the entry. The slice is shared and must not be
// modified. An unknown name gives an error that errors.Is reports as fs.ErrNotExist.
func (f *Files) Open(name string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.load()
	i, ok := f.index[name]
	if !ok {
		return nil, fmt.Errorf("bundle %s: no entry %q: %w", f.dir, name, fs.ErrNotExist)
	}
	if f.data[i] == nil {
		raw, err := fs.ReadFile(f.fsys, f.dir+"/"+name+".gz")
		if err != nil {
			return nil, err
		}
		data, err := gunzip(raw)
		if err != nil {
			return nil, fmt.Errorf("bundle %s/%s.gz: %w", f.dir, name, err)
		}
		f.data[i] = data
	}
	return f.data[i], nil
}

func (f *Files) load() {
	if f.index != nil {
		return
	}
	entries, err := fs.ReadDir(f.fsys, f.dir)
	if err != nil {
		panic(err) // the directory is part of the binary
	}
	f.index = make(map[string]int, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		// go:embed never stores a file that starts with a dot or an underscore; skip them under any fs.FS.
		if entry.IsDir() || !strings.HasSuffix(name, ".gz") || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		name = strings.TrimSuffix(name, ".gz")
		f.index[name] = len(f.names)
		f.names = append(f.names, name)
	}
	f.data = make([][]byte, len(f.names))
}

func gunzip(raw []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(reader, maxEntry+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxEntry {
		return nil, fmt.Errorf("entry is larger than %d bytes", maxEntry)
	}
	return data, reader.Close()
}
