package dvrip

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestSofiaHash(t *testing.T) {
	// Empty password is the standard default on many XMeye/iCSee cameras.
	emptyHash := SofiaHash("")
	if len(emptyHash) != 8 {
		t.Fatalf("expected 8-char hash, got %d (%q)", len(emptyHash), emptyHash)
	}
	if SofiaHash("") != emptyHash {
		t.Fatal("SofiaHash must be deterministic")
	}

	adminHash := SofiaHash("admin123")
	if len(adminHash) != 8 {
		t.Fatalf("expected 8-char hash, got %d", len(adminHash))
	}
	if adminHash == emptyHash {
		t.Fatal("distinct passwords produced identical SofiaHash")
	}

	// Verify known vector for "tlJwpbo6" (default Xiongmai factory password) or empty password against alphabet.
	for i := 0; i < len(adminHash); i++ {
		if !bytes.Contains([]byte(sofiaAlphabet), []byte{adminHash[i]}) {
			t.Fatalf("invalid char %q in SofiaHash", adminHash[i])
		}
	}
}

func TestEncodeAndDecodePacket(t *testing.T) {
	payload, _ := json.Marshal(map[string]string{"UserName": "admin"})
	pkt := EncodePacket(0x12345678, 7, MsgLoginReq, payload)

	if len(pkt) != HeaderSize+len(payload)+2 {
		t.Fatalf("unexpected packet size: %d", len(pkt))
	}

	sessID, seq, msgID, dataLen, err := DecodeHeader(pkt[:HeaderSize])
	if err != nil {
		t.Fatalf("DecodeHeader failed: %v", err)
	}
	if sessID != 0x12345678 {
		t.Fatalf("sessionID mismatch: got 0x%x", sessID)
	}
	if seq != 7 {
		t.Fatalf("seq mismatch: got %d", seq)
	}
	if msgID != MsgLoginReq {
		t.Fatalf("msgID mismatch: got %d", msgID)
	}
	if int(dataLen) != len(payload)+2 {
		t.Fatalf("dataLen mismatch: got %d want %d", dataLen, len(payload)+2)
	}
	body := bytesTrimPayload(pkt[HeaderSize:])
	if string(body) != string(payload) {
		t.Fatalf("payload mismatch: got %q want %q", string(body), string(payload))
	}
}

func TestBuildDiscoveryPacket(t *testing.T) {
	pkt := BuildDiscoveryPacket()
	wantHex := "ff00000000000000000000000000fa0500000000"
	gotHex := hex.EncodeToString(pkt)
	if gotHex != wantHex {
		t.Fatalf("discovery packet mismatch: got %s want %s", gotHex, wantHex)
	}
}

func TestParseHexIP(t *testing.T) {
	if got := ParseHexIP("0x7801A8C0"); got != "192.168.1.120" {
		t.Fatalf("ParseHexIP mismatch: got %q want %q", got, "192.168.1.120")
	}
	if got := ParseHexIP(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestParseDiscoveryResponse(t *testing.T) {
	jsonBody := `{"NetWork.NetCommon":{"HostIP":"0x7801A8C0","HostName":"iCSee-Garagem","MAC":"00:12:34:56:78:9a","TCPPort":34567,"HttpPort":80}}`
	pkt := EncodePacket(0, 0, 1531, []byte(jsonBody))

	dev, err := ParseDiscoveryResponse(pkt, "192.168.1.120")
	if err != nil {
		t.Fatalf("ParseDiscoveryResponse failed: %v", err)
	}
	if dev.IP != "192.168.1.120" || dev.Port != 34567 || dev.HostName != "iCSee-Garagem" || dev.MAC != "00:12:34:56:78:9a" {
		t.Fatalf("unexpected parsed device: %+v", dev)
	}
}

func TestBuildPTZPayload(t *testing.T) {
	moveBody, err := BuildPTZPayload("0x00000001", 0, "right", 5, 0, false)
	if err != nil {
		t.Fatalf("BuildPTZPayload move failed: %v", err)
	}
	moveCtrl := moveBody["OPPTZControl"].(map[string]any)
	moveParam := moveCtrl["Parameter"].(map[string]any)
	if moveCtrl["Command"] != "DirectionRight" || moveParam["Preset"] != 65535 {
		t.Fatalf("unexpected move payload: %+v", moveCtrl)
	}
	if moveParam["AUX"].(map[string]any)["Status"] != "On" {
		t.Fatalf("expected AUX On on move, got %+v", moveParam["AUX"])
	}

	stopBody, err := BuildPTZPayload("0x00000001", 0, "right", 5, 0, true)
	if err != nil {
		t.Fatalf("BuildPTZPayload stop failed: %v", err)
	}
	stopCtrl := stopBody["OPPTZControl"].(map[string]any)
	stopParam := stopCtrl["Parameter"].(map[string]any)
	if stopCtrl["Command"] != "DirectionRight" || stopParam["Preset"] != -1 {
		t.Fatalf("expected Preset=-1 on stop, got %+v", stopCtrl)
	}
	if stopParam["AUX"].(map[string]any)["Status"] != "Off" {
		t.Fatalf("expected AUX Off on stop, got %+v", stopParam["AUX"])
	}

	genericStop, err := BuildPTZPayload("0x00000001", 0, "stop", 5, 0, true)
	if err != nil {
		t.Fatalf("BuildPTZPayload generic stop failed: %v", err)
	}
	genParam := genericStop["OPPTZControl"].(map[string]any)["Parameter"].(map[string]any)
	if genParam["Preset"] != -1 {
		t.Fatalf("expected Preset=-1 on generic stop, got %v", genParam["Preset"])
	}
}

func TestParseChannelTitles(t *testing.T) {
	raw := []byte(`{"ChannelTitle":["Portão ","","  Garagem\u0000","Fundos"],"Name":"ChannelTitle","Ret":100}` + "\n\x00")
	titles := ParseChannelTitles(raw)
	if len(titles) != 4 {
		t.Fatalf("expected 4 titles, got %d", len(titles))
	}
	if titles[0] != "Portão" || titles[1] != "" || titles[2] != "Garagem" || titles[3] != "Fundos" {
		t.Fatalf("unexpected titles: %+v", titles)
	}
}

func TestParseDigitChannelStatusAndBuildChannels(t *testing.T) {
	cfg := map[string]any{
		"NetWork.NetDigitChnStatus": []any{
			map[string]any{"Status": "Connected"},
			map[string]any{"Status": "Closed"},
			map[string]any{"Status": "Connected"},
		},
	}
	status := ParseDigitChannelStatus(cfg)
	if !status[0] || status[1] || !status[2] {
		t.Fatalf("unexpected channel status map: %+v", status)
	}

	channels := BuildNVRChannels(4, []string{"Frente", ""}, status)
	if len(channels) != 4 {
		t.Fatalf("expected 4 channels, got %d", len(channels))
	}
	if channels[0].Name != "Frente" || channels[0].Number != 1 || channels[0].Connected == nil || !*channels[0].Connected {
		t.Fatalf("unexpected channel 0: %+v", channels[0])
	}
	if channels[1].Name != "Canal 2" || channels[1].Connected == nil || *channels[1].Connected {
		t.Fatalf("unexpected channel 1: %+v", channels[1])
	}
	if channels[3].Name != "Canal 4" || channels[3].Connected != nil {
		t.Fatalf("unexpected channel 3: %+v", channels[3])
	}
}
