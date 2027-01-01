package player

import (
	"airlink/internal/cast"
	"bytes"
	"testing"
)

func TestWindowUpdatePacket(t *testing.T) {
	p := cast.Native()
	p.OnTop = true
	p.Fit = "stretched"
	got := windowPacket(cast.Update{ID: 123, Fields: cast.Fit | cast.Top, Profile: p})
	if !bytes.Equal(got, []byte{0, 0, 0, 123, 3, 2, 1, 0}) {
		t.Fatal(got)
	}
}
