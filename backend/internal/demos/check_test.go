package demos_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/LuftigerLuca/granata/backend/internal/demos"
)

const demoHeader = "PBDEMS2\x00offsets."

// frame is a frame of a demo: command, tick, size and data.
func frame(command, tick uint64, data string) string {
	var out []byte
	for _, n := range []uint64{command, tick, uint64(len(data))} {
		out = binary.AppendUvarint(out, n)
	}
	return string(out) + data
}

// validDemo is a complete demo. Command 71 is command 7 with compressed data.
var validDemo = demoHeader + frame(1, 1<<32-1, "file header") + frame(71, 300, strings.Repeat("x", 1000)) + frame(0, 300, "") + frame(2, 300, "file info")

func TestCheck(t *testing.T) {
	disk := errors.New("disk failure")
	for name, tc := range map[string]struct {
		demo io.Reader
		want error
	}{
		"a complete demo":          {strings.NewReader(validDemo), nil},
		"an empty file":            {strings.NewReader(""), demos.ErrIncomplete},
		"only a part of the start": {strings.NewReader(demoHeader[:12]), demos.ErrIncomplete},
		"no frames":                {strings.NewReader(demoHeader), demos.ErrIncomplete},
		"cut off in a frame":       {strings.NewReader(validDemo[:500]), demos.ErrIncomplete},
		"cut off before the end":   {strings.NewReader(demoHeader + frame(1, 0, "file header")), demos.ErrIncomplete},
		"a CS:GO demo":             {strings.NewReader("HL2DEMO\x00" + strings.Repeat("x", 100)), demos.ErrDamaged},
		"an impossible command":    {strings.NewReader(demoHeader + frame(500, 0, "")), demos.ErrDamaged},
		"an impossible size":       {bytes.NewReader(binary.AppendUvarint([]byte(demoHeader+"\x01\x01"), 1<<40)), demos.ErrDamaged},
		"the disk fails":           {io.MultiReader(strings.NewReader(demoHeader), iotest.ErrReader(disk)), disk},
	} {
		if err := demos.Check(tc.demo); !errors.Is(err, tc.want) {
			t.Errorf("%s: Check() = %v, want %v", name, err, tc.want)
		}
	}
}
