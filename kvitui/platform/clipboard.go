package platform

import (
	"encoding/binary"
	"unicode/utf16"
)

// WindowsClipboardPicture answers the picture on Windows' clipboard as PNG
// bytes when the program runs on Windows or under Windows Subsystem for Linux
// (WSL), and false anywhere else or when Windows' clipboard holds no
// picture. Ask only after unison's clipboard has shown no picture.
//
// On Windows, unison's clipboard reads text only: it looks a type up by its
// uniform type name ("public.png"), which no Windows program puts on the
// clipboard, so the picture is read from Windows' own formats instead.
//
// Under WSL the program's window is an X11 window, and WSLg's bridge between
// Windows' clipboard and X11 offers X11 programs text only, so a picture
// copied in Windows never appears on unison's clipboard. PowerShell is asked
// for it instead, as a Windows program WSL runs. That takes about 0.65 s and
// the caller waits for it.
func WindowsClipboardPicture() ([]byte, bool) { return windowsClipboardPicture() }

// WindowsClipboardFiles answers the full paths of the files and folders on
// Windows' clipboard, in the order Windows lists them, when the program runs
// on Windows and someone copied or cut them, as Explorer's Copy and Cut do.
// It answers nil when the clipboard holds none, and on every other system,
// Windows Subsystem for Linux included. The files are neither opened nor
// checked: one may have been moved or deleted since it was copied.
//
// unison's clipboard reads text only on Windows, so it never shows copied
// files. A program that copies files may put their names or a picture on the
// clipboard as well, so an app that takes files on a paste asks for them
// before it asks for a picture or for text.
func WindowsClipboardFiles() []string { return windowsClipboardFiles() }

// The parts of a DROPFILES structure, which is how Windows holds a list of
// files on the clipboard: the offset of the list from the structure's start,
// a point and a flag that only a drag uses, and whether the list is in
// UTF-16.
const (
	dropListOffset = 0
	dropWideOffset = 16
	dropHeaderSize = 20
)

// droppedFiles reads the paths out of a DROPFILES structure and the list
// after it, in which a zero ends each path and an empty path ends the list.
// It answers nil for data that is not one. A list in the old Windows code
// page rather than UTF-16, which programs from before Windows 2000 wrote, is
// taken for no files.
func droppedFiles(data []byte) []string {
	if len(data) < dropHeaderSize || binary.LittleEndian.Uint32(data[dropWideOffset:]) == 0 {
		return nil
	}
	start := uint64(binary.LittleEndian.Uint32(data[dropListOffset:]))
	if start < dropHeaderSize || start > uint64(len(data)) {
		return nil
	}
	var paths []string
	var units []uint16
	for list := data[start:]; len(list) >= 2; list = list[2:] {
		unit := binary.LittleEndian.Uint16(list)
		if unit != 0 {
			units = append(units, unit)
			continue
		}
		if len(units) == 0 {
			break
		}
		paths = append(paths, string(utf16.Decode(units)))
		units = units[:0]
	}
	return paths
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")
