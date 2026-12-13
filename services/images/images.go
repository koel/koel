// Package images stores the images users and libraries give Koel, resized and re-encoded as WebP onto the images
// disk.
package images

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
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

var ErrEmptyImage = errors.New("the image encoded to nothing")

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
	exists, err := Exists(ctx, &fileName)
	if !exists || err != nil {
		return nil, err
	}

	return storage.Use(disk).Get(ctx, key(ctx, fileName))
}

func Delete(ctx context.Context, fileNames ...string) error {
	for _, fileName := range fileNames {
		exists, err := Exists(ctx, &fileName)
		if err != nil {
			return err
		}

		if exists {
			if err := storage.Use(disk).Delete(ctx, key(ctx, fileName)); err != nil {
				return err
			}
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

func encode(source []byte, config WritingConfig) ([]byte, error) {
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
