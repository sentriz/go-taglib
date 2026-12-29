package taglib_test

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
)

// long is 32 bits wide in wasm32: a file of 2 GiB must be read all the same.
func TestLargeFile(t *testing.T) {
	src, err := os.ReadFile("testdata/eg.m4a")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int64{1<<31 - 1, 1 << 31, 3 << 30} {
		path := filepath.Join(t.TempDir(), "large.m4a")
		pad := binary.BigEndian.AppendUint32(nil, uint32(size-int64(len(src))))
		if err := os.WriteFile(path, append(append(src[:len(src):len(src)], pad...), "free"...), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, size); err != nil {
			t.Fatal(err)
		}
		if err := taglib.WriteTags(path, map[string][]string{taglib.Title: {"Fog"}}, 0); err != nil {
			t.Errorf("%d: write: %v", size, err)
		}
		tags, err := taglib.ReadTags(path)
		if err != nil || len(tags[taglib.Title]) != 1 || tags[taglib.Title][0] != "Fog" {
			t.Errorf("%d: tags %v, %v", size, tags, err)
		}
		if p, err := taglib.ReadProperties(path); err != nil || p.Length == 0 {
			t.Errorf("%d: length %v, %v", size, p.Length, err)
		}
		os.Remove(path)
	}
}
