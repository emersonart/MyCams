package discovery

import (
	"context"
	"testing"
)

func TestExpandCIDR(t *testing.T) {
	ips, err := expandCIDR("192.168.1.0/24", 1024)
	if err != nil {
		t.Fatalf("expandCIDR failed: %v", err)
	}
	if len(ips) != 254 {
		t.Fatalf("expected 254 hosts in /24, got %d", len(ips))
	}
	if ips[0] != "192.168.1.1" || ips[len(ips)-1] != "192.168.1.254" {
		t.Fatalf("unexpected range: %s .. %s", ips[0], ips[len(ips)-1])
	}

	if _, err := expandCIDR("10.0.0.0/16", 1024); err == nil {
		t.Fatal("expected /16 CIDR to be rejected")
	}
	if _, err := expandCIDR("8.8.8.0/24", 1024); err == nil {
		t.Fatal("expected public CIDR to be rejected")
	}
}

func TestClassifyCamera(t *testing.T) {
	icsee := &FoundCamera{IP: "192.168.1.10", Ports: []int{80, 554, 34567}}
	classifyCamera(icsee)
	if icsee.SuggestedBrand != "icsee" || icsee.SuggestedStream != "dvrip" || icsee.SuggestedControl != "dvrip" {
		t.Fatalf("unexpected classification for iCSee: %+v", icsee)
	}

	yoosee := &FoundCamera{IP: "192.168.1.20", Ports: []int{554, 5000}}
	classifyCamera(yoosee)
	if yoosee.SuggestedBrand != "yoosee" || yoosee.SuggestedCtrlPort != 5000 {
		t.Fatalf("unexpected classification for Yoosee: %+v", yoosee)
	}
}

func TestDetectLocalSubnetsEnvOverride(t *testing.T) {
	subnets, method := DetectLocalSubnets(context.Background(), "192.168.15.0/24, invalid, 10.0.0.0/24")
	if method != "env" {
		t.Fatalf("expected env method, got %q", method)
	}
	if len(subnets) != 2 || subnets[0] != "192.168.15.0/24" || subnets[1] != "10.0.0.0/24" {
		t.Fatalf("unexpected subnets: %+v", subnets)
	}
}
