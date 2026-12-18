package onvif

import (
	"crypto/sha1"
	"encoding/base64"
	"strings"
	"testing"
)

func TestComputePasswordDigest(t *testing.T) {
	nonce := []byte("1234567890abcdef")
	created := "2026-12-17T12:00:00Z"
	password := "camera-pass"

	got := ComputePasswordDigest(nonce, created, password)
	h := sha1.New()
	h.Write(nonce)
	h.Write([]byte(created))
	h.Write([]byte(password))
	want := base64.StdEncoding.EncodeToString(h.Sum(nil))

	if got != want {
		t.Fatalf("digest mismatch: got %q want %q", got, want)
	}

	hdr := BuildSecurityHeader("admin", "secret")
	if !strings.Contains(hdr, "<Username>admin</Username>") || !strings.Contains(hdr, "<PasswordDigest") && !strings.Contains(hdr, "PasswordDigest") {
		t.Fatalf("unexpected WS-Security header: %s", hdr)
	}
}

func TestParseProfilesAndStreamURI(t *testing.T) {
	profilesXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope">
  <s:Body>
    <trt:GetProfilesResponse xmlns:trt="http://www.onvif.org/ver10/media/wsdl">
      <trt:Profiles token="MainProfileToken">
        <tt:Name xmlns:tt="http://www.onvif.org/ver10/schema">MainStream</tt:Name>
      </trt:Profiles>
      <trt:Profiles token="SubProfileToken">
        <tt:Name xmlns:tt="http://www.onvif.org/ver10/schema">SubStream</tt:Name>
      </trt:Profiles>
    </trt:GetProfilesResponse>
  </s:Body>
</s:Envelope>`)

	profiles := ParseProfilesXML(profilesXML)
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}
	if profiles[0].Token != "MainProfileToken" || profiles[0].Name != "MainStream" {
		t.Fatalf("unexpected first profile: %+v", profiles[0])
	}
	if profiles[1].Token != "SubProfileToken" || profiles[1].Name != "SubStream" {
		t.Fatalf("unexpected second profile: %+v", profiles[1])
	}

	streamXML := []byte(`<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope">
  <s:Body>
    <trt:GetStreamUriResponse>
      <trt:MediaUri>
        <tt:Uri>rtsp://192.168.1.50:554/cam/realmonitor?channel=1&amp;subtype=0</tt:Uri>
      </trt:MediaUri>
    </trt:GetStreamUriResponse>
  </s:Body>
</s:Envelope>`)

	uri := extractFirstTag(streamXML, "Uri")
	want := "rtsp://192.168.1.50:554/cam/realmonitor?channel=1&subtype=0"
	if uri != want {
		t.Fatalf("uri mismatch: got %q want %q", uri, want)
	}
}

func TestIsSameHostHTTPURL(t *testing.T) {
	if !isSameHostHTTPURL("http://192.168.1.50:8080/onvif/ptz_service", "192.168.1.50") {
		t.Fatal("expected same-host http XAddr to be accepted")
	}
	for _, bad := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://127.0.0.1:8080/api/users",
		"file:///etc/passwd",
		"ftp://192.168.1.50/a",
	} {
		if isSameHostHTTPURL(bad, "192.168.1.50") {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}
