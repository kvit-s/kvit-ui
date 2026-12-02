package phone

// Pictures chosen on the phone and sent with a form. The page's script
// makes each one a PNG of at most PictureSide pixels on its long side
// before it is sent, which also reads the iPhone's own HEIC; a picture that
// arrives otherwise (a JPEG, a GIF or a WebP, from a page without the
// script) is made one here.

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// PictureSide is the longest side a picture from the phone is kept with: a
// phone's photograph is 4,032 pixels wide, more than an agent needs to read
// it.
const PictureSide = 2560

// FormLimit is how much of a form with pictures is kept in memory, for
// http.Request.ParseMultipartForm.
const FormLimit = 64 << 20

// PictureMost is the largest PNG a picture is taken as.
const PictureMost = 25 << 20

// PictureAsPNG is a picture the phone sent (a PNG, a JPEG, a GIF or a
// WebP), scaled to PictureSide at most and encoded as a PNG; a PNG already
// small enough is kept as it is. The error's words say what is wrong for
// the page to show.
func PictureAsPNG(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, FormLimit+1))
	if err != nil || len(data) > FormLimit {
		return nil, errors.New("A picture is too large")
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("A picture is not a PNG, JPEG, GIF or WebP")
	}
	bounds := picture.Bounds()
	scaled := false
	if longest := max(bounds.Dx(), bounds.Dy()); longest > PictureSide {
		scale := float64(PictureSide) / float64(longest)
		smaller := image.NewNRGBA(image.Rect(0, 0, max(1, int(float64(bounds.Dx())*scale)),
			max(1, int(float64(bounds.Dy())*scale))))
		draw.CatmullRom.Scale(smaller, smaller.Bounds(), picture, bounds, draw.Src, nil)
		picture, scaled = smaller, true
	}
	if scaled || !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		var b bytes.Buffer
		if err := png.Encode(&b, picture); err != nil {
			return nil, err
		}
		data = b.Bytes()
	}
	if len(data) > PictureMost {
		return nil, errors.New("A picture is larger than 25 MB")
	}
	return data, nil
}

// PicturesOf are the pictures a form sent in its field named field, each as
// a PNG (PictureAsPNG), in the order they were chosen; none for a form
// without them. The caller has parsed the form with ParseMultipartForm.
func PicturesOf(r *http.Request, field string) ([][]byte, error) {
	if r.MultipartForm == nil {
		return nil, nil
	}
	var pictures [][]byte
	for _, header := range r.MultipartForm.File[field] {
		file, err := header.Open()
		if err != nil {
			return nil, errors.New("A picture could not be read")
		}
		picture, err := PictureAsPNG(file)
		file.Close()
		if err != nil {
			return nil, err
		}
		pictures = append(pictures, picture)
	}
	return pictures, nil
}
