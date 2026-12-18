package discovery

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mycams/mycams/internal/drivers/dvrip"
	"github.com/mycams/mycams/internal/drivers/onvif"
)

// FoundCamera represents a candidate camera discovered on the local network.
type FoundCamera struct {
	IP                string `json:"ip"`
	Ports             []int  `json:"ports"`
	HostName          string `json:"hostName,omitempty"`
	MAC               string `json:"mac,omitempty"`
	SuggestedBrand    string `json:"suggestedBrand"`
	SuggestedStream   string `json:"suggestedStreamProtocol"`
	SuggestedControl  string `json:"suggestedControlProtocol"`
	SuggestedPort     int    `json:"suggestedPort"`
	SuggestedCtrlPort int    `json:"suggestedControlPort"`
	Source            string `json:"source"`
	Scopes            string `json:"scopes,omitempty"`
	AlreadyAdded      bool   `json:"alreadyAdded"`
	ExistingCameraID  *int64 `json:"existingCameraId,omitempty"`
}

// ScanResult wraps discovered cameras along with the scanned subnets and detection strategy.
type ScanResult struct {
	Devices         []FoundCamera `json:"devices"`
	ScannedSubnets  []string      `json:"scannedSubnets"`
	DetectionMethod string        `json:"detectionMethod"`
}

var probePorts = []int{34567, 554, 80, 5000, 8000, 8899}

var commonResidentialSubnets = []string{
	"192.168.0.0/24",
	"192.168.1.0/24",
	"192.168.15.0/24",
	"192.168.100.0/24",
	"192.168.2.0/24",
	"192.168.3.0/24",
	"192.168.31.0/24",
	"192.168.68.0/24",
	"10.0.0.0/24",
	"10.0.1.0/24",
}

// DetectLocalSubnets resolves LAN subnets automatically using:
// 1) Explicit LAN_SUBNET env override (comma-separated CIDRs),
// 2) Host/container non-virtual private network interfaces,
// 3) Parallel gateway pre-probe for common residential subnets when running inside Docker bridge.
func DetectLocalSubnets(ctx context.Context, envSubnet string) ([]string, string) {
	if strings.TrimSpace(envSubnet) != "" {
		var out []string
		for _, part := range strings.Split(envSubnet, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if _, _, err := net.ParseCIDR(part); err == nil {
				out = append(out, part)
			}
		}
		if len(out) > 0 {
			return out, "env"
		}
	}

	if ifaceSubnets := detectInterfaceSubnets(); len(ifaceSubnets) > 0 {
		return ifaceSubnets, "interface"
	}

	if probed := probeCommonGateways(ctx); len(probed) > 0 {
		return probed, "gateway-probe"
	}

	return []string{}, "none"
}

func detectInterfaceSubnets() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	var primary []string
	var secondary172 []string

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if isVirtualInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || !ip4.IsPrivate() {
				continue
			}
			cidr24 := fmt.Sprintf("%d.%d.%d.0/24", ip4[0], ip4[1], ip4[2])
			if _, exists := seen[cidr24]; exists {
				continue
			}
			seen[cidr24] = struct{}{}

			// 172.16.0.0/12 is frequently Docker's default bridge network; keep it only if no 192.168/10 exists.
			if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
				secondary172 = append(secondary172, cidr24)
			} else {
				primary = append(primary, cidr24)
			}
		}
	}

	if len(primary) > 0 {
		sort.Strings(primary)
		return primary
	}
	// Do not return Docker bridge 172.17.x.x as LAN if we can gateway-probe real residential LANs.
	_ = secondary172
	return nil
}

func isVirtualInterface(name string) bool {
	low := strings.ToLower(name)
	for _, prefix := range []string{"docker", "br-", "veth", "virbr", "cni", "flannel", "cali", "tailscale", "wg", "tun", "tap"} {
		if strings.HasPrefix(low, prefix) {
			return true
		}
	}
	return false
}

func probeCommonGateways(ctx context.Context) []string {
	type probeRes struct {
		idx  int
		cidr string
		ok   bool
	}
	resCh := make(chan probeRes, len(commonResidentialSubnets))
	var wg sync.WaitGroup

	for i, cidr := range commonResidentialSubnets {
		wg.Add(1)
		go func(idx int, sub string) {
			defer wg.Done()
			gatewayIP := strings.TrimSuffix(sub, ".0/24") + ".1"
			active := false
			for _, port := range []int{80, 443, 53} {
				if ctx.Err() != nil {
					return
				}
				if hostRespondsTCP(gatewayIP, port, 300*time.Millisecond) {
					active = true
					break
				}
			}
			resCh <- probeRes{idx: idx, cidr: sub, ok: active}
		}(i, cidr)
	}

	wg.Wait()
	close(resCh)

	var hits []probeRes
	for r := range resCh {
		if r.ok {
			hits = append(hits, r)
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].idx < hits[j].idx })

	var out []string
	for _, h := range hits {
		out = append(out, h.cidr)
		if len(out) >= 3 {
			break
		}
	}
	return out
}

// hostRespondsTCP returns true if TCP connects OR actively refuses (ECONNREFUSED),
// which proves a live router/gateway exists at that IP behind Docker NAT.
func hostRespondsTCP(ip string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
	if err == nil {
		_ = conn.Close()
		return true
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

// Scan combines DVRIP UDP broadcast, ONVIF WS-Discovery, and concurrent TCP probing
// over either an explicit CIDR or automatically detected LAN subnets.
func Scan(ctx context.Context, cidr string, envSubnet string) (*ScanResult, error) {
	results := make(map[string]*FoundCamera)
	var mu sync.Mutex

	var (
		dvripDevices []dvrip.DiscoveredDVRIP
		wsDevices    []onvif.DiscoveredDevice
		subnets      []string
		method       string
	)

	var preWG sync.WaitGroup
	preWG.Add(3)

	go func() {
		defer preWG.Done()
		dvripDevices, _ = dvrip.DiscoverBroadcast(ctx, 2*time.Second)
	}()

	go func() {
		defer preWG.Done()
		wsDevices, _ = onvif.DiscoverWSDiscovery(ctx, 2*time.Second)
	}()

	go func() {
		defer preWG.Done()
		if strings.TrimSpace(cidr) != "" {
			subnets = []string{strings.TrimSpace(cidr)}
			method = "manual"
		} else {
			subnets, method = DetectLocalSubnets(ctx, envSubnet)
		}
	}()

	preWG.Wait()

	// Merge DVRIP UDP broadcast hits
	for _, dev := range dvripDevices {
		port := dev.Port
		if port <= 0 {
			port = 34567
		}
		results[dev.IP] = &FoundCamera{
			IP:                dev.IP,
			Ports:             []int{port},
			HostName:          dev.HostName,
			MAC:               dev.MAC,
			SuggestedBrand:    "icsee",
			SuggestedStream:   "dvrip",
			SuggestedControl:  "dvrip",
			SuggestedPort:     port,
			SuggestedCtrlPort: port,
			Source:            "dvrip-broadcast",
		}
	}

	// Merge WS-Discovery hits
	for _, dev := range wsDevices {
		if existing, ok := results[dev.IP]; ok {
			existing.Ports = mergeUniqueInts(existing.Ports, []int{dev.Port})
			existing.Scopes = dev.Scopes
			existing.Source = mergeSource(existing.Source, "ws-discovery")
			continue
		}
		fc := &FoundCamera{
			IP:                dev.IP,
			Ports:             []int{dev.Port},
			SuggestedBrand:    dev.Brand,
			SuggestedStream:   "rtsp",
			SuggestedControl:  "onvif",
			SuggestedPort:     554,
			SuggestedCtrlPort: dev.Port,
			Source:            "ws-discovery",
			Scopes:            dev.Scopes,
		}
		if dev.Brand == "icsee" {
			fc.SuggestedStream = "dvrip"
			fc.SuggestedControl = "dvrip"
			fc.SuggestedPort = 34567
			fc.SuggestedCtrlPort = 34567
		}
		results[dev.IP] = fc
	}

	// Concurrent TCP scan across all target subnets
	var allIPs []string
	for _, sub := range subnets {
		ips, err := expandCIDR(sub, 1024)
		if err != nil {
			if method == "manual" {
				return nil, err
			}
			continue
		}
		allIPs = append(allIPs, ips...)
	}

	if len(allIPs) > 0 {
		jobs := make(chan string, 256)
		var wg sync.WaitGroup
		workers := 96
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for ip := range jobs {
					var openPorts []int
					for _, p := range probePorts {
						if ctx.Err() != nil {
							return
						}
						if tcpOpen(ip, p, 400*time.Millisecond) {
							openPorts = append(openPorts, p)
						}
					}
					if len(openPorts) == 0 {
						continue
					}
					mu.Lock()
					existing, ok := results[ip]
					if !ok {
						existing = &FoundCamera{
							IP:     ip,
							Source: "tcp-scan",
						}
						results[ip] = existing
					} else {
						existing.Source = mergeSource(existing.Source, "tcp")
					}
					existing.Ports = mergeUniqueInts(existing.Ports, openPorts)
					classifyCamera(existing)
					mu.Unlock()
				}
			}()
		}

		for _, ip := range allIPs {
			select {
			case <-ctx.Done():
				break
			case jobs <- ip:
			}
		}
		close(jobs)
		wg.Wait()
	}

	out := make([]FoundCamera, 0, len(results))
	for _, v := range results {
		classifyCamera(v)
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].IP < out[j].IP
	})

	if subnets == nil {
		subnets = []string{}
	}
	return &ScanResult{
		Devices:         out,
		ScannedSubnets:  subnets,
		DetectionMethod: method,
	}, nil
}

func mergeSource(existing, next string) string {
	if existing == "" {
		return next
	}
	for _, p := range strings.Split(existing, "+") {
		if p == next {
			return existing
		}
	}
	return existing + "+" + next
}

func classifyCamera(fc *FoundCamera) {
	has := func(port int) bool {
		for _, p := range fc.Ports {
			if p == port {
				return true
			}
		}
		return false
	}
	switch {
	case has(34567):
		fc.SuggestedBrand = "icsee"
		fc.SuggestedStream = "dvrip"
		fc.SuggestedControl = "dvrip"
		fc.SuggestedPort = 34567
		fc.SuggestedCtrlPort = 34567
	case has(5000):
		if fc.SuggestedBrand == "" || fc.SuggestedBrand == "generic" {
			fc.SuggestedBrand = "yoosee"
		}
		fc.SuggestedStream = "rtsp"
		fc.SuggestedControl = "onvif"
		fc.SuggestedPort = 554
		fc.SuggestedCtrlPort = 5000
	case has(8899):
		if fc.SuggestedBrand == "" {
			fc.SuggestedBrand = "generic"
		}
		fc.SuggestedStream = "rtsp"
		fc.SuggestedControl = "onvif"
		fc.SuggestedPort = 554
		fc.SuggestedCtrlPort = 8899
	case has(554):
		if fc.SuggestedBrand == "" {
			fc.SuggestedBrand = "generic"
		}
		fc.SuggestedStream = "rtsp"
		if fc.SuggestedControl == "" {
			fc.SuggestedControl = "onvif"
		}
		fc.SuggestedPort = 554
		if fc.SuggestedCtrlPort == 0 {
			if has(80) {
				fc.SuggestedCtrlPort = 80
			} else if has(8000) {
				fc.SuggestedCtrlPort = 8000
			} else {
				fc.SuggestedCtrlPort = 80
			}
		}
	}
}

func tcpOpen(ip string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func mergeUniqueInts(a, b []int) []int {
	seen := make(map[int]struct{}, len(a)+len(b))
	for _, v := range a {
		seen[v] = struct{}{}
	}
	for _, v := range b {
		seen[v] = struct{}{}
	}
	out := make([]int, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}

func expandCIDR(cidr string, maxHosts int) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return nil, fmt.Errorf("only IPv4 CIDR is supported")
	}
	if !ip4.IsPrivate() {
		return nil, fmt.Errorf("only private RFC1918 IPv4 CIDR ranges are allowed")
	}
	ones, bits := ipNet.Mask.Size()
	if bits-ones > 10 {
		return nil, fmt.Errorf("CIDR too large (max /22 = 1024 hosts)")
	}
	start := binary.BigEndian.Uint32(ipNet.IP.To4())
	hostCount := 1 << (bits - ones)
	if hostCount > maxHosts {
		return nil, fmt.Errorf("CIDR exceeds %d hosts limit", maxHosts)
	}
	var ips []string
	for i := 1; i < hostCount-1; i++ {
		val := start + uint32(i)
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, val)
		ips = append(ips, net.IP(b).String())
	}
	return ips, nil
}
