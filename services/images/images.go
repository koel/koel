// Package images stores the images users and libraries give Koel, resized and re-encoded as WebP onto the images
// disk.
package images

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"strings"

	"github.com/anthonynsimon/bild/blur"
	"github.com/anthonynsimon/bild/transform"
	_ "github.com/gen2brain/gav1d/avif"
	"github.com/kolesa-team/go-webp/v2/encoder"
	"github.com/kolesa-team/go-webp/v2/webp"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	_ "golang.org/x/image/bmp"

	"app/services"
)

const disk = "images"

// maxDecodedSize is how many bytes of memory a decoded image may take.
const maxDecodedSize = 512 << 20

var (
	ErrEmptyImage    = errors.New("the image encoded to nothing")
	ErrImageTooLarge = errors.New("the image has too many pixels")
)

// WritingConfig is how an image is written: its WebP quality, the widest it may be, and an optional blur.
type WritingConfig struct {
	Quality  float32
	MaxWidth int
	Blur     float64
}

var DefaultWritingConfig = WritingConfig{Quality: 80, MaxWidth: 640}

// StoreBytes writes the image under fileName, or under a new name when fileName is empty, and returns the name.
func StoreBytes(ctx context.Context, source []byte, config WritingConfig, fileName string) (string, error) {
	encoded, err := encode(source, config)
	if err != nil {
		return "", err
	}

	if fileName == "" {
		fileName = str.ULID() + ".webp"
	}

	if err := storage.Use(disk).Put(ctx, key(ctx, fileName), encoded); err != nil {
		return "", err
	}

	return fileName, nil
}

func Exists(ctx context.Context, fileName *string) (bool, error) {
	if fileName == nil || *fileName == "" {
		return false, nil
	}

	return storage.Use(disk).Exists(ctx, key(ctx, *fileName))
}

// Get reads the image, or nil when it isn't there.
func Get(ctx context.Context, fileName string) ([]byte, error) {
	if fileName == "" {
		return nil, nil
	}

	contents, err := storage.Use(disk).Get(ctx, key(ctx, fileName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return contents, err
}

// Location is the disk and the path to serve the image from.
func Location(ctx context.Context, fileName string) (*storage.Disk, string) {
	return storage.Use(disk), key(ctx, fileName)
}

func Delete(ctx context.Context, fileNames ...string) error {
	for _, fileName := range fileNames {
		if fileName == "" {
			continue
		}

		if err := storage.Use(disk).Delete(ctx, key(ctx, fileName)); err != nil {
			return err
		}
	}

	return nil
}

// DeleteReplaced removes an image that is no longer used, with its thumbnail when it has one.
func DeleteReplaced(ctx context.Context, fileName *string, hasThumbnail bool) error {
	if fileName == nil || *fileName == "" {
		return nil
	}

	names := []string{*fileName}
	if hasThumbnail {
		names = append(names, ThumbnailFileName(*fileName))
	}

	return Delete(ctx, names...)
}

func ThumbnailFileName(fileName string) string {
	dot := strings.LastIndex(fileName, ".")
	if dot < 0 {
		return fileName + "_thumb." + fileName
	}

	return fileName[:dot] + "_thumb" + fileName[dot:]
}

// IsImage reports whether the bytes are in a format Koel can decode.
func IsImage(source []byte) bool {
	_, _, err := image.DecodeConfig(bytes.NewReader(source))

	return err == nil
}

func key(ctx context.Context, fileName string) string {
	koel := services.From(ctx).Koel
	directory := koel.ImageDirectory()
	if koel.StoresImagesLocally() || directory == "" {
		return fileName
	}

	return directory + "/" + fileName
}

var progressiveJPEGMarker = []byte{0xFF, 0xC2}

// decodedSize is about how much memory decoding takes. Go keeps every coefficient of a progressive JPEG until the
// last scan.
func decodedSize(source []byte, header image.Config, format string) int64 {
	bytesPerPixel := int64(4)

	switch {
	case format == "jpeg" && bytes.Contains(source, progressiveJPEGMarker):
		bytesPerPixel = 16
	case header.ColorModel == color.RGBA64Model || header.ColorModel == color.NRGBA64Model:
		bytesPerPixel = 8
	}

	return int64(header.Width) * int64(header.Height) * bytesPerPixel
}

func encode(source []byte, config WritingConfig) ([]byte, error) {
	header, format, err := image.DecodeConfig(bytes.NewReader(source))
	if err != nil {
		return nil, err
	}

	if decodedSize(source, header, format) > maxDecodedSize {
		return nil, ErrImageTooLarge
	}

	decoded, _, err := image.Decode(bytes.NewReader(source))
	if err != nil {
		return nil, err
	}

	decoded = scaleDown(decoded, config.MaxWidth)
	if config.Blur > 0 {
		decoded = blur.Gaussian(decoded, config.Blur)
	}

	options, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, min(config.Quality, 100))
	if err != nil {
		return nil, err
	}

	var encoded bytes.Buffer
	if err := webp.Encode(&encoded, decoded, options); err != nil {
		return nil, err
	}

	if encoded.Len() == 0 {
		return nil, ErrEmptyImage
	}

	return encoded.Bytes(), nil
}

func scaleDown(source image.Image, maxWidth int) image.Image {
	bounds := source.Bounds()
	if bounds.Dx() <= maxWidth {
		return source
	}

	height := max(bounds.Dy()*maxWidth/bounds.Dx(), 1)

	return transform.Resize(source, maxWidth, height, transform.Lanczos)
}
