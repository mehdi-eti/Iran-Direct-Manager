package engine

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/certificate"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/adapter/service"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/dns/transport"
	"github.com/sagernet/sing-box/dns/transport/local"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/protocol/direct"
	"github.com/sagernet/sing-box/protocol/tun"
	wg "github.com/sagernet/sing-box/protocol/wireguard"
	sbjson "github.com/sagernet/sing/common/json"
	singservice "github.com/sagernet/sing/service"
	"golang.org/x/sys/windows"
)

type Runtime struct {
	traffic   trafficTracker
	instance  *box.Box
	dnsRouter adapter.DNSRouter
	cancel    context.CancelFunc
	since     time.Time
	owner     windows.Handle
}
type Status struct {
	Running   bool       `json:"running"`
	TUN       bool       `json:"tun"`
	Since     *time.Time `json:"since,omitempty"`
	Handshake string     `json:"handshake"`
}

func (r *Runtime) Status() Status {
	status := Status{Running: r.instance != nil, Handshake: "unobserved"}
	if status.Running {
		t := r.since
		status.Since = &t
	}
	if iface, err := net.InterfaceByName(Interface); err == nil {
		status.TUN = iface.Flags&net.FlagUp != 0
	}
	return status
}
func open(config []byte) (*box.Box, adapter.DNSRouter, context.CancelFunc, error) {
	in := inbound.NewRegistry()
	tun.RegisterInbound(in)
	out := outbound.NewRegistry()
	direct.RegisterOutbound(out)
	ep := endpoint.NewRegistry()
	wg.RegisterEndpoint(ep)
	resolvers := dns.NewTransportRegistry()
	local.RegisterTransport(resolvers)
	transport.RegisterUDP(resolvers)
	transport.RegisterTCP(resolvers)
	transport.RegisterTLS(resolvers)
	transport.RegisterHTTPS(resolvers)
	base := singservice.ContextWithDefaultRegistry(context.Background())
	ctx, cancel := context.WithCancel(box.Context(base, in, out, ep, resolvers, service.NewRegistry(), certificate.NewRegistry()))
	opts, err := sbjson.UnmarshalExtendedContext[option.Options](ctx, config)
	if err != nil {
		cancel()
		return nil, nil, nil, errors.New("sing-box could not parse the generated configuration")
	}
	instance, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		cancel()
		return nil, nil, nil, errors.New("sing-box rejected the generated configuration")
	}
	return instance, singservice.FromContext[adapter.DNSRouter](ctx), cancel, nil
}
func (r *Runtime) Check(config []byte) error {
	instance, _, cancel, err := open(config)
	if err != nil {
		return err
	}
	defer cancel()
	_ = instance.Close()
	return nil
}
func (r *Runtime) Start(config []byte) error {
	if r.instance != nil {
		return errors.New("Routing engine is already running")
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Administrator permission is required to create the Windows TUN adapter. Close the portable application and reopen it using Run as administrator")
	}
	name, err := windows.UTF16PtrFromString(`Global\IranDirectManager.TUN.v1`)
	if err != nil {
		return err
	}
	owner, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if owner != 0 {
			_ = windows.CloseHandle(owner)
		}
		return errors.New("Could not reserve routing ownership. Stop any other installed or portable instance")
	}
	retained := false
	defer func() {
		if !retained {
			_ = windows.CloseHandle(owner)
		}
	}()
	if adapters, err := Adapters(); err != nil {
		return errors.New("Could not inspect Windows network adapters")
	} else {
		for _, a := range adapters {
			if a.Up && IsOwnInterface(a.Name) {
				return errors.New("A managed adapter is already active. Stop its owner before starting routing")
			}
			if a.Up && a.Conflict {
				return errors.New("Disconnect the competing VPN adapter " + a.Name + " before starting routing")
			}
		}
	}
	instance, resolver, cancel, err := open(config)
	if err != nil {
		return err
	}
	instance.Router().AppendTracker(&r.traffic)
	if instance.Start() != nil {
		_ = instance.Close()
		cancel()
		return errors.New("sing-box could not start the Windows TUN. Check Windows privileges, Wintun installation, occupied interfaces and the selected profile")
	}
	r.instance, r.cancel, r.since = instance, cancel, time.Now().UTC()
	r.owner = owner
	retained = true
	r.dnsRouter = resolver
	for range 20 {
		if r.Status().TUN {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = r.Stop()
	return errors.New("Windows did not report the managed TUN interface as up")
}
func (r *Runtime) Stop() error {
	if r.instance == nil {
		return nil
	}
	defer func() {
		_ = windows.CloseHandle(r.owner)
		r.owner = 0
	}()
	r.dnsRouter = nil
	if err := r.instance.Close(); err != nil {
		r.cancel()
		r.instance = nil
		return errors.New("Windows reported an error while closing the routing engine")
	}
	r.cancel()
	r.instance = nil
	return nil
}
func (r *Runtime) FlushDNS() error {
	if r.dnsRouter == nil {
		return errors.New("Start the routing engine before clearing its DNS cache")
	}
	r.dnsRouter.ClearCache()
	return nil
}
func (r *Runtime) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	if r.dnsRouter == nil {
		return nil, errors.New("The routing engine resolver is unavailable")
	}
	return r.dnsRouter.Lookup(ctx, host, adapter.DNSQueryOptions{})
}
func Conflict(description string) bool {
	s := strings.ToLower(description)
	for _, token := range []string{"wireguard", "wintun", "expressvpn", "openvpn", "tailscale", "tap-windows", "zerotier", "vpn tunnel"} {
		if strings.Contains(s, token) {
			return true
		}
	}
	return false
}
