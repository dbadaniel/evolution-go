package send_service

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/chai2010/webp"
)

func TestCarouselJPEGThumbnail(t *testing.T) {
	for _, tc := range []struct {
		name               string
		w, h, wantW, wantH int
		format             string
	}{
		{"small PNG", 80, 40, 80, 40, "png"},
		{"small WebP", 80, 40, 80, 40, "webp"},
		{"landscape JPEG", 1200, 600, 600, 300, "jpeg"},
		{"portrait PNG", 300, 1200, 150, 600, "png"},
		{"thin landscape", 1200, 1, 600, 1, "png"},
		{"thin portrait", 1, 1200, 1, 600, "png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := image.NewNRGBA(image.Rect(0, 0, tc.w, tc.h))
			var input bytes.Buffer
			var err error
			switch tc.format {
			case "png":
				err = png.Encode(&input, src)
			case "webp":
				err = webp.Encode(&input, src, &webp.Options{Lossless: true})
			default:
				err = jpeg.Encode(&input, src, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			original := bytes.Clone(input.Bytes())
			thumbnail, err := carouselJPEGThumbnail(input.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(thumbnail))
			if err != nil {
				t.Fatalf("not JPEG: %v", err)
			}
			if decoded.Bounds().Dx() != tc.wantW || decoded.Bounds().Dy() != tc.wantH {
				t.Fatalf("dimensions %v, want %dx%d", decoded.Bounds(), tc.wantW, tc.wantH)
			}
			if tc.format != "jpeg" {
				pixel := color.NRGBAModel.Convert(decoded.At(0, 0)).(color.NRGBA)
				if pixel.R < 250 || pixel.G < 250 || pixel.B < 250 {
					t.Fatalf("transparent background is not white: %v", pixel)
				}
			}
			if !bytes.Equal(original, input.Bytes()) {
				t.Fatal("original media changed")
			}
		})
	}
}

func TestCarouselJPEGThumbnailRejectsInvalidImage(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("invalid image"), {0xff, 0xd8, 0xff}} {
		if result, err := carouselJPEGThumbnail(data); err == nil || len(result) != 0 {
			t.Fatalf("invalid input returned %d bytes, error %v", len(result), err)
		}
	}
}
