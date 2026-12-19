//go:build windows

package engine

import (
	"context"
	"net"
	"sync/atomic"

	"github.com/sagernet/sing-box/adapter"
	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	N "github.com/sagernet/sing/common/network"
)

// TrafficCounters count application payload routed through the managed TUN.
type TrafficCounters struct{ DirectUpload, DirectDownload, VPNUpload, VPNDownload int64 }
type trafficTracker struct{ directUp, directDown, vpnUp, vpnDown atomic.Int64 }

func (t *trafficTracker) counters(out adapter.Outbound) (*atomic.Int64, *atomic.Int64) {
	switch out.Tag() {
	case "direct":
		return &t.directUp, &t.directDown
	case "vpn":
		return &t.vpnUp, &t.vpnDown
	}
	return nil, nil
}
func (t *trafficTracker) RoutedConnection(_ context.Context, c net.Conn, _ adapter.InboundContext, _ adapter.Rule, out adapter.Outbound) net.Conn {
	up, down := t.counters(out)
	if up == nil {
		return c
	}
	return bufio.NewInt64CounterConn(c, []*atomic.Int64{up}, []*atomic.Int64{down})
}
func (t *trafficTracker) RoutedPacketConnection(_ context.Context, c N.PacketConn, _ adapter.InboundContext, _ adapter.Rule, out adapter.Outbound) N.PacketConn {
	up, down := t.counters(out)
	if up == nil {
		return c
	}
	return bufio.NewInt64CounterPacketConn(c, []*atomic.Int64{up}, nil, []*atomic.Int64{down}, nil)
}
func (t *trafficTracker) RoutedFlow(_ context.Context, _ adapter.InboundContext, _ adapter.Rule, out adapter.Outbound) tun.FlowTracker {
	up, down := t.counters(out)
	if up == nil {
		return nil
	}
	return &trafficFlow{up, down}
}

type trafficFlow struct{ up, down *atomic.Int64 }

func (*trafficFlow) AttachFlow(tun.FlowHandle)     {}
func (t *trafficFlow) CountForward(n int)          { t.up.Add(int64(n)) }
func (t *trafficFlow) CountReverse(n int)          { t.down.Add(int64(n)) }
func (*trafficFlow) FlowEstablished()              {}
func (*trafficFlow) CloseFlow(tun.FlowCloseReason) {}
func (r *Runtime) Traffic() TrafficCounters {
	return TrafficCounters{r.traffic.directUp.Load(), r.traffic.directDown.Load(), r.traffic.vpnUp.Load(), r.traffic.vpnDown.Load()}
}
