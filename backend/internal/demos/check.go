package demos

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

// Reasons why a demo cannot be processed.
var (
	ErrIncomplete = errors.New("the demo ends too early, the download was probably not finished")
	ErrDamaged    = errors.New("the demo is damaged")
)

const (
	// headerSize is the size of the magic bytes and two offsets in front of the first frame.
	headerSize = 16

	commandStop       = 0
	commandCompressed = 64
	maxCommand        = 63
)

// magic is how every CS2 demo starts. CS:GO demos start with "HL2DEMO".
var magic = []byte("PBDEMS2\x00")

// isDemo tells by the first bytes whether a file is a CS2 demo.
func isDemo(start []byte) bool { return bytes.HasPrefix(start, magic) }

// Check reads a CS2 demo from the start to its end mark without looking into the
// frames. A frame is its command, its tick and its size as varints, and the data.
func Check(r io.Reader) error {
	in := bufio.NewReaderSize(r, 1<<20)
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(in, header); err != nil {
		return tooShort(err)
	}
	if !isDemo(header) {
		return ErrDamaged
	}
	for {
		var frame [3]uint64
		for i := range frame {
			value, err := binary.ReadUvarint(in)
			if err != nil {
				return tooShort(err)
			}
			frame[i] = value
		}
		command, size := frame[0]&^commandCompressed, frame[2]
		if command > maxCommand || size > MaxSize {
			return ErrDamaged
		}
		if command == commandStop {
			return nil
		}
		if _, err := io.CopyN(io.Discard, in, int64(size)); err != nil { //nolint:gosec // at most MaxSize
			return tooShort(err)
		}
	}
}

// tooShort turns the end of the file into ErrIncomplete and keeps other failures.
func tooShort(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return ErrIncomplete
	}
	return err
}
