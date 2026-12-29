package taglib_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.senan.xyz/taglib"
)

const maxOffset = 1<<32 - 1 // of a chunk in "stco"

// long has 32 bits in wasm32: files of 2 GiB and more must be read and written
// all the same.
func TestLargeFile(t *testing.T) {
	boxes := boxesOf(t, "testdata/eg.m4a")
	for _, size := range []int64{1<<31 - 1, 1 << 31, 3 << 30, 5 << 30} {
		// The sound before "moov", as ffmpeg writes it, and after.
		checkLarge(t, size, sparse(t, boxes["ftyp"], boxes["mdat"], hole(size), boxes["moov"]))
		checkLarge(t, size, sparse(t, boxes["ftyp"], boxes["mdat"], boxes["moov"], hole(size)))
	}
}

func checkLarge(t *testing.T, size int64, path string) {
	t.Helper()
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

// Tags that would push a chunk past what "stco" can say are refused: the offset
// would wrap around and the sound be lost. Those that find room are written.
func TestLargeChunkOffset(t *testing.T) {
	boxes := boxesOf(t, "testdata/eg.m4a")
	const room = 30_000
	moov := bytes.Clone(boxes["moov"])
	stco := bytes.Index(moov, []byte("stco"))
	binary.BigEndian.PutUint32(moov[stco+12:], maxOffset-room)

	before := int64(len(boxes["ftyp"]) + len(moov))
	path := sparse(t, boxes["ftyp"], moov, hole(maxOffset-room-8-before), boxes["mdat"])
	for _, one := range []struct {
		comment string
		written bool
	}{{"old", true}, {strings.Repeat("x", 2*room), false}, {"new", true}} {
		err := taglib.WriteTags(path, map[string][]string{taglib.Comment: {one.comment}}, 0)
		if (err == nil) != one.written {
			t.Errorf("%d bytes: %v", len(one.comment), err)
		}
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	head := make([]byte, 1<<16)
	if _, err := file.Read(head); err != nil {
		t.Fatal(err)
	}
	if got := binary.BigEndian.Uint32(head[bytes.Index(head, []byte("stco"))+12:]); got < maxOffset-room {
		t.Errorf("chunk at %d", got)
	}
}

// A file just past 4 GiB has a length that is small in 32 bits; what is read at
// once was cut to that.
func TestLargeReadWhole(t *testing.T) {
	boxes := boxesOf(t, "testdata/eg.m4a")
	text, image := strings.Repeat("Wet and dark. ", 500), bytes.Repeat([]byte("picture "), 25_000)
	path := sparse(t, boxes["ftyp"], boxes["mdat"], hole(1<<32-100_000), boxes["moov"])
	if err := taglib.WriteTags(path, map[string][]string{taglib.Comment: {text}}, 0); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteImage(path, image); err != nil {
		t.Fatal(err)
	}

	tags, err := taglib.ReadTags(path)
	if err != nil || len(tags[taglib.Comment]) != 1 || tags[taglib.Comment][0] != text {
		t.Errorf("comment: %d bytes, %v", len(strings.Join(tags[taglib.Comment], "")), err)
	}
	if got, err := taglib.ReadImage(path); err != nil || !bytes.Equal(got, image) {
		t.Errorf("image: %d bytes, %v", len(got), err)
	}
}

// The size a WAV names has 32 bits: tags that do not fit below are refused, not
// written with a size that wrapped around.
func TestLargeWAV(t *testing.T) {
	data, err := os.ReadFile("testdata/eg.wav")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int64{maxOffset - 100, 5 << 30} {
		path := filepath.Join(t.TempDir(), "large.wav")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, size); err != nil {
			t.Fatal(err)
		}
		if err := taglib.WriteTags(path, map[string][]string{taglib.Title: {"Fog"}}, 0); err == nil {
			t.Errorf("%d: written", size)
		}
		os.Remove(path)
	}
}

// hole is a "free" box of that size with a 64-bit length, written sparse.
type hole int64

func boxesOf(t *testing.T, path string) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	boxes := map[string][]byte{}
	for len(data) > 0 {
		n := binary.BigEndian.Uint32(data)
		boxes[string(data[4:8])] = data[:n]
		data = data[n:]
	}
	return boxes
}

func sparse(t *testing.T, parts ...any) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "large.m4a"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var at int64
	for _, part := range parts {
		data, _ := part.([]byte)
		size := int64(len(data))
		if gap, ok := part.(hole); ok {
			size = int64(gap)
			data = append([]byte{0, 0, 0, 1}, "free"...)
			data = binary.BigEndian.AppendUint64(data, uint64(size))
		}
		if _, err := file.WriteAt(data, at); err != nil {
			t.Fatal(err)
		}
		at += size
	}
	if err := file.Truncate(at); err != nil {
		t.Fatal(err)
	}
	return file.Name()
}
