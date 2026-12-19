//go:build windows

package engine

import (
	"context"
	"github.com/sagernet/sing-box/adapter"
	"io"
	"net"
	"sync/atomic"
	"testing"
)

type taggedOutbound struct {
	adapter.Outbound
	tag string
}

func (o taggedOutbound) Tag() string { return o.tag }
func TestTrafficFlowCountsDirections(t *testing.T) {
	var up, down atomic.Int64
	flow := trafficFlow{&up, &down}
	flow.CountForward(123)
	flow.CountReverse(456)
	if up.Load() != 123 || down.Load() != 456 {
		t.Fatalf("up=%d down=%d", up.Load(), down.Load())
	}
}
func TestTrafficTCPSeparatesRoutesAndDirections(t *testing.T) {
	tracker := &trafficTracker{}
	for _, tag := range []string{"direct", "vpn"} {
		local, peer := net.Pipe()
		wrapped := tracker.RoutedConnection(context.Background(), local, adapter.InboundContext{}, nil, taggedOutbound{tag: tag})
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = peer.Write([]byte("upload"))
			buf := make([]byte, 8)
			_, _ = io.ReadFull(peer, buf)
		}()
		buf := make([]byte, 6)
		if _, err := io.ReadFull(wrapped, buf); err != nil {
			t.Fatal(err)
		}
		if _, err := wrapped.Write([]byte("download")); err != nil {
			t.Fatal(err)
		}
		<-done
		wrapped.Close()
		peer.Close()
	}
	if tracker.directUp.Load() != 6 || tracker.vpnUp.Load() != 6 || tracker.directDown.Load() != 8 || tracker.vpnDown.Load() != 8 {
		t.Fatalf("counters: %d %d %d %d", tracker.directUp.Load(), tracker.directDown.Load(), tracker.vpnUp.Load(), tracker.vpnDown.Load())
	}
}
