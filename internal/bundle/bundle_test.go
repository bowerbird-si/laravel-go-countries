package bundle

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestFilesOpenGzippedEntries(t *testing.T) {
	fsys := fstest.MapFS{
		"data/eg.json.gz":        &fstest.MapFile{Data: gzipBytes([]byte(`{"name":"Egypt"}`))},
		"data/nl.json.gz":        &fstest.MapFile{Data: gzipBytes([]byte(`{}`))},
		"data/notes.txt":         &fstest.MapFile{Data: []byte("not an entry")},
		"data/.hidden.json.gz":   &fstest.MapFile{Data: gzipBytes([]byte(`1`))},
		"data/other/ignored.gz":  &fstest.MapFile{Data: gzipBytes([]byte(`2`))},
		"other/x.json.gz":        &fstest.MapFile{Data: gzipBytes([]byte(`3`))},
		"data/corrupt.json.gz":   &fstest.MapFile{Data: []byte("not gzip")},
		"data/oversized.json.gz": &fstest.MapFile{Data: gzipBytes(bytes.Repeat([]byte("x"), maxEntry+1))},
	}
	files := New(fsys, "data")
	if got := files.Names(); len(got) != 4 {
		t.Fatalf("Names() = %v, want the four *.gz entries of data, the dot file left out", got)
	}
	data, err := files.Open("eg.json")
	if err != nil || string(data) != `{"name":"Egypt"}` {
		t.Fatalf("Open(eg.json) = %q, %v", data, err)
	}
	again, _ := files.Open("eg.json")
	if &data[0] != &again[0] {
		t.Error("Open decompressed a second time instead of returning the cached bytes")
	}
	for name, want := range map[string]error{
		"missing.json": fs.ErrNotExist,
		"eg.json.gz":   fs.ErrNotExist,
		"notes.txt":    fs.ErrNotExist,
	} {
		if _, err := files.Open(name); !errors.Is(err, want) {
			t.Errorf("Open(%q) = %v, want %v", name, err, want)
		}
	}
	if _, err := files.Open("corrupt.json"); err == nil {
		t.Error("a corrupt entry gave no error")
	}
	if _, err := files.Open("oversized.json"); err == nil {
		t.Error("an entry past the size limit gave no error")
	}
}

func gzipBytes(data []byte) []byte {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write(data)
	w.Close()
	return buf.Bytes()
}
