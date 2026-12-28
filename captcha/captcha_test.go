// Copyright 2011 Dmitry Chestnykh. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package captcha

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

// The current API returns the digit code, rather than an ID for a global store.
func TestNew(t *testing.T) {
	for _, n := range []int{0, 1, DefaultLen, 10} {
		code := NewLen(n)
		if len(code) != n {
			t.Fatalf("length %d: got %d", n, len(code))
		}
		for _, digit := range code {
			if digit < '0' || digit > '9' {
				t.Fatalf("invalid digit %q", digit)
			}
		}
	}
	if len(New()) != DefaultLen {
		t.Fatal("New did not use the default length")
	}
}

func TestWriteImage(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteImage(&buf, "012345", StdWidth, StdHeight); err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != StdWidth || img.Bounds().Dy() != StdHeight {
		t.Fatalf("unexpected image size: %v", img.Bounds())
	}
}

func TestWriteAudio(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteAudio(&buf, "012345", "en"); err != nil {
		t.Fatal(err)
	}
	wav := buf.Bytes()
	if len(wav) <= 44 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		t.Fatal("expected a nonempty WAV representation")
	}
	if size := binary.LittleEndian.Uint32(wav[4:8]); int(size)+8 != len(wav) {
		t.Fatalf("invalid RIFF size: %d, file length: %d", size, len(wav))
	}
}

func TestRandomDigits(t *testing.T) {
	d1 := RandomDigits(10)
	for _, v := range d1 {
		if v > 9 {
			t.Errorf("digits not in range 0-9: %v", d1)
		}
	}
	d2 := RandomDigits(10)
	if bytes.Equal(d1, d2) {
		t.Errorf("digits seem to be not random")
	}
}
