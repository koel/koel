// Package icy reads and writes the titles that internet radio stations mix into their audio: after every so many bytes
// of audio comes one length byte, then that many 16-byte units of metadata.
package icy

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	unit           = 16
	maxUnits       = 255
	titlePrefix    = "StreamTitle='"
	titleSuffix    = "';"
	maxTitleLength = maxUnits*unit - len(titlePrefix+titleSuffix)
)

var streamTitle = regexp.MustCompile(`(?s)StreamTitle='(.*?)'(?:;|$)`)

// Reader gives a station's audio without the metadata, and each title in it to onTitle.
type Reader struct {
	source    io.Reader
	interval  int
	audioLeft int
	onTitle   func(title string)
}

func NewReader(source io.Reader, interval int, onTitle func(title string)) *Reader {
	return &Reader{source: source, interval: interval, audioLeft: interval, onTitle: onTitle}
}

func (reader *Reader) Read(audio []byte) (int, error) {
	if reader.audioLeft == 0 {
		if err := reader.readMetadata(); err != nil {
			return 0, err
		}

		reader.audioLeft = reader.interval
	}

	count, err := reader.source.Read(audio[:min(len(audio), reader.audioLeft)])
	reader.audioLeft -= count

	return count, err
}

func (reader *Reader) readMetadata() error {
	var units [1]byte
	if _, err := io.ReadFull(reader.source, units[:]); err != nil {
		return err
	}

	metadata := make([]byte, int(units[0])*unit)
	if _, err := io.ReadFull(reader.source, metadata); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return io.EOF
		}

		return err
	}

	if title := titleIn(metadata); title != "" {
		reader.onTitle(title)
	}

	return nil
}

func titleIn(metadata []byte) string {
	match := streamTitle.FindSubmatch(bytes.TrimRight(metadata, "\x00"))
	if match == nil {
		return ""
	}

	return strings.TrimSpace(strings.ToValidUTF8(string(match[1]), string(utf8.RuneError)))
}

// Writer mixes the titles into the audio it writes. A title it already sent goes as an empty block.
type Writer struct {
	destination io.Writer
	interval    int
	audioLeft   int
	sentTitle   *string
}

func NewWriter(destination io.Writer, interval int) *Writer {
	return &Writer{destination: destination, interval: interval, audioLeft: interval}
}

func (writer *Writer) WriteAudio(audio []byte, title string) error {
	var mixed bytes.Buffer
	for len(audio) > 0 {
		taken := min(writer.audioLeft, len(audio))
		mixed.Write(audio[:taken])
		audio = audio[taken:]
		writer.audioLeft -= taken

		if writer.audioLeft == 0 {
			mixed.Write(writer.metadataOf(title))
			writer.audioLeft = writer.interval
		}
	}

	_, err := writer.destination.Write(mixed.Bytes())

	return err
}

func (writer *Writer) metadataOf(title string) []byte {
	if writer.sentTitle != nil && *writer.sentTitle == title {
		return []byte{0}
	}

	writer.sentTitle = &title

	text := titlePrefix + truncate(title, maxTitleLength) + titleSuffix
	units := (len(text) + unit - 1) / unit
	metadata := make([]byte, 1+units*unit)
	metadata[0] = byte(units)
	copy(metadata[1:], text)

	return metadata
}

func truncate(text string, size int) string {
	if len(text) <= size {
		return text
	}

	for !utf8.RuneStart(text[size]) {
		size--
	}

	return text[:size]
}
