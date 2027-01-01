package direct

import (
	"airlink/internal/cast"
	"bytes"
	"context"
	"testing"
	"time"
)

func TestLivePacketAndRefusedAck(t *testing.T) {
	p := cast.Native()
	p.SetOutput(cast.Computer)
	req := cast.Update{ID: 49, Fields: cast.MobileFields, Profile: p}
	b := mobilePacket(req)
	if !bytes.Equal(b, []byte{3, 0, 0, 0, 49, 120, 0, 0, 0, 0, 0, 120, 0, 32, 2}) {
		t.Fatal(b)
	}
	var x cast.Exchange
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	got := x.Apply(func(u cast.Update) error {
		if x.Ack(42, cast.Sound, nil) || x.Ack(49, cast.Fit, nil) {
			t.Fatal("错误的回报污染会话")
		}
		if !x.Ack(49, cast.Sound|cast.Bitrate, nil) {
			t.Fatal("回报被拒绝")
		}
		return nil
	})(ctx, req)
	if got != cast.Sound|cast.Bitrate {
		t.Fatal(got)
	}
}
