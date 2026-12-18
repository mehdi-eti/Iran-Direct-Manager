package geoip

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"directmanager/internal/rules"
	"directmanager/internal/state"
	"go4.org/netipx"
)

func parse(body io.Reader, ipv6 bool) ([]netip.Prefix, error) {
	prefixes := []netip.Prefix{}
	limited := &io.LimitedReader{R: body, N: (8 << 20) + 1}
	scan := bufio.NewScanner(limited)
	for scan.Scan() {
		row := strings.TrimSpace(scan.Text())
		if row == "" || strings.HasPrefix(row, "#") {
			continue
		}
		p, err := netip.ParsePrefix(row)
		if err != nil || p.Addr().Is6() != ipv6 || p.Addr().Is4In6() || p != p.Masked() || !p.Addr().IsGlobalUnicast() || p.Addr().IsPrivate() || p.Bits() < 8 || len(prefixes) >= 100000 {
			return nil, errors.New("Country list contains an invalid or overly broad network")
		}
		prefixes = append(prefixes, p)
	}
	if limited.N == 0 {
		return nil, errors.New("Country list exceeds 8 MB")
	}
	return prefixes, scan.Err()
}

func corroborate(list []netip.Prefix, official []string) ([]netip.Prefix, error) {
	var allocated netipx.IPSetBuilder
	for _, record := range official {
		if p, err := netip.ParsePrefix(record); err == nil {
			allocated.AddPrefix(p)
			continue
		}
		if r, err := netipx.ParseIPRange(record); err == nil {
			allocated.AddRange(r)
			continue
		}
		return nil, errors.New("Invalid prefix in independent country allocation data")
	}
	allocation, err := allocated.IPSet()
	if err != nil {
		return nil, err
	}
	var accepted netipx.IPSetBuilder
	matched := 0
	for _, prefix := range list {
		if allocation.OverlapsPrefix(prefix) {
			matched++
			accepted.AddPrefix(prefix)
		}
	}
	if matched*4 < len(list)*3 {
		return nil, errors.New("Country sources disagree on too many networks")
	}
	accepted.Intersect(allocation)
	verified, err := accepted.IPSet()
	if err != nil {
		return nil, err
	}
	return verified.Prefixes(), nil
}

func Fetch(ctx context.Context, code string) (state.Geo, error) {
	if !slices.Contains(rules.Countries(), code) {
		return state.Geo{}, errors.New("Unknown country")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	get := func(url string) (io.ReadCloser, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("Country source returned HTTP %d", resp.StatusCode)
		}
		if resp.ContentLength > 8<<20 {
			resp.Body.Close()
			return nil, errors.New("Country list exceeds 8 MB")
		}
		return resp.Body, nil
	}
	// RIPEstat confirms the requested country against independent RIR allocation data.
	body, err := get("https://stat.ripe.net/data/country-resource-list/data.json?resource=" + code)
	if err != nil {
		return state.Geo{}, err
	}
	var registry struct {
		Data struct {
			Resources struct {
				IPv4 []string `json:"ipv4"`
				IPv6 []string `json:"ipv6"`
			} `json:"resources"`
		} `json:"data"`
	}
	err = json.NewDecoder(io.LimitReader(body, 8<<20)).Decode(&registry)
	body.Close()
	if err != nil {
		return state.Geo{}, errors.New("Could not validate country allocation metadata")
	}
	var result state.Geo
	lower := strings.ToLower(code)
	sources := []string{"https://www.ipdeny.com/ipblocks/data/aggregated/" + lower + "-aggregated.zone", "https://www.ipdeny.com/ipv6/ipaddresses/aggregated/" + lower + "-aggregated.zone"}
	for i, url := range sources {
		official := registry.Data.Resources.IPv4
		if i == 1 {
			official = registry.Data.Resources.IPv6
		}
		body, err = get(url)
		if err != nil {
			if len(official) == 0 && strings.Contains(err.Error(), "HTTP 404") {
				continue
			}
			return state.Geo{}, err
		}
		list, parseErr := parse(body, i == 1)
		body.Close()
		if parseErr != nil {
			return state.Geo{}, parseErr
		}
		if (len(official) == 0) != (len(list) == 0) {
			return state.Geo{}, errors.New("Country sources disagree on available address families")
		}
		confirmed, err := corroborate(list, official)
		if err != nil {
			return state.Geo{}, err
		}
		result.Prefixes = append(result.Prefixes, confirmed...)
	}
	if len(result.Prefixes) == 0 {
		return state.Geo{}, errors.New("No country networks are available")
	}
	result.Updated = time.Now().UTC()
	return result, nil
}
