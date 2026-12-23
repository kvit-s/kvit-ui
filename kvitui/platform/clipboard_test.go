package platform

import (
	"encoding/binary"
	"slices"
	"testing"
	"unicode/utf16"
)

// dropFiles builds what Windows puts on the clipboard for copied files: a
// DROPFILES structure whose list of paths starts at offset.
func dropFiles(offset int, wide bool, list string) []byte {
	data := make([]byte, offset)
	binary.LittleEndian.PutUint32(data[dropListOffset:], uint32(offset))
	if !wide {
		return append(data, list...)
	}
	binary.LittleEndian.PutUint32(data[dropWideOffset:], 1)
	for _, unit := range utf16.Encode([]rune(list)) {
		data = binary.LittleEndian.AppendUint16(data, unit)
	}
	return data
}

func TestDroppedFilesReadsThePathsOfCopiedFiles(t *testing.T) {
	const one, two, emoji = `C:\Work\report.pdf`, `D:\Szkolenia\zażółć gęślą.txt`, `\\nas\share\🙂 party`
	for name, test := range map[string]struct {
		data []byte
		want []string
	}{
		"one file":                       {dropFiles(20, true, one+"\x00\x00"), []string{one}},
		"three":                          {dropFiles(20, true, one+"\x00"+two+"\x00"+emoji+"\x00\x00"), []string{one, two, emoji}},
		"a list further on":              {dropFiles(28, true, one+"\x00\x00"), []string{one}},
		"room left after the list":       {dropFiles(20, true, one+"\x00\x00left over\x00"), []string{one}},
		"no end to the list":             {dropFiles(20, true, one+"\x00"+two), []string{one}},
		"an odd byte at the end":         {append(dropFiles(20, true, one+"\x00"), 'x'), []string{one}},
		"no files":                       {dropFiles(20, true, "\x00\x00"), nil},
		"nothing after the header":       {dropFiles(20, true, ""), nil},
		"the old code page":              {dropFiles(20, false, one+"\x00\x00"), nil},
		"nothing on the clipboard":       {nil, nil},
		"less than a header":             {make([]byte, 19), nil},
		"a list that starts in no place": {func() []byte { d := dropFiles(20, true, one+"\x00\x00"); d[3] = 0xff; return d }(), nil},
		"a list inside the header":       {func() []byte { d := dropFiles(20, true, one+"\x00\x00"); d[0] = 4; return d }(), nil},
	} {
		if got := droppedFiles(test.data); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}
