package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestParseAdbDevices(t *testing.T) {
	raw := `List of devices attached
* daemon not running; starting now at tcp:5037
R58M123456A            device product:a52sxq model:SM_A528B device:a52sxq transport_id:1
192.168.0.105:5555     device product:marble model:23049PCD8G device:marble transport_id:2
ABCDEF12345            unauthorized transport_id:3
`
	devs := ParseAdbDevices(raw)
	if len(devs) != 3 {
		t.Fatalf("expected 3 devices, got %d", len(devs))
	}
	if devs[0].Serial != "R58M123456A" || devs[0].IsWifi || devs[0].Model != "SM A528B" {
		t.Fatalf("unexpected USB device: %+v", devs[0])
	}
	if devs[1].Serial != "192.168.0.105:5555" || !devs[1].IsWifi || devs[1].Model != "23049PCD8G" {
		t.Fatalf("unexpected Wi-Fi device: %+v", devs[1])
	}
	if devs[2].State != "unauthorized" {
		t.Fatalf("unexpected unauthorized state: %+v", devs[2])
	}
}

func TestParseWifiIPAndBattery(t *testing.T) {
	addr := "12: wlan0: <BROADCAST,MULTICAST,UP,LOWER_UP>\n    inet 192.168.1.44/24 brd 192.168.1.255 scope global wlan0\n"
	if ip := ParseWifiIP(addr, ""); ip != "192.168.1.44" {
		t.Fatalf("expected 192.168.1.44, got %q", ip)
	}
	route := "192.168.0.0/24 dev wlan0 proto kernel scope link src 192.168.0.77\n"
	if ip := ParseWifiIP("", route); ip != "192.168.0.77" {
		t.Fatalf("expected 192.168.0.77, got %q", ip)
	}
	lvl, ok := ParseBatteryLevel("Current Battery Service state:\n  level: 82\n")
	if !ok || lvl != 82 {
		t.Fatalf("expected 82, got %d (ok=%v)", lvl, ok)
	}
}

func TestParseCallStateDualSim(t *testing.T) {
	// Call waiting: slot 0 offhook, slot 1 ringing -> must report RINGING (1)
	dump := `Phone Id=0
  mCallState=2
  mCallIncomingNumber=
Phone Id=1
  mCallState=1
  mCallIncomingNumber=+8801712345678
`
	info := ParseCallState(dump)
	if info.State != 1 || info.Label != "RINGING" || info.Number != "+8801712345678" {
		t.Fatalf("unexpected call info: %+v", info)
	}

	idle := ParseCallState("  mCallState=0\n  mCallIncomingNumber=null\n")
	if idle.State != 0 || idle.Label != "Idle" || idle.Number != "" {
		t.Fatalf("unexpected idle info: %+v", idle)
	}
}

func TestParseIPPortAndScrcpyArgs(t *testing.T) {
	ip, port, ok := ParseIPPort("192.168.0.105", 5555)
	if !ok || ip != "192.168.0.105" || port != 5555 {
		t.Fatalf("unexpected default port parse: %s %d %v", ip, port, ok)
	}
	ip, port, ok = ParseIPPort("192.168.0.105:41235", 5555)
	if !ok || ip != "192.168.0.105" || port != 41235 {
		t.Fatalf("unexpected explicit port parse: %s %d %v", ip, port, ok)
	}
	cfg := DefaultConfig()
	args := BuildScrcpyArgs("192.168.0.105:5555", cfg, true)
	foundNoAudio := false
	for _, a := range args {
		if a == "--no-audio" {
			foundNoAudio = true
		}
	}
	if !foundNoAudio {
		t.Fatalf("expected --no-audio when forceNoAudio=true, got %v", args)
	}
}

func TestFindScrcpyAssetURLAndConfigAndZip(t *testing.T) {
	sample := []byte(`{
		"tag_name": "v3.3.3",
		"assets": [
			{"name": "scrcpy-linux-x86_64-v3.3.3.tar.gz", "browser_download_url": "https://example.com/linux.tar.gz"},
			{"name": "scrcpy-win64-v3.3.3.zip", "browser_download_url": "https://example.com/scrcpy-win64-v3.3.3.zip"}
		]
	}`)
	name, url, err := FindScrcpyAssetURL(sample)
	if err != nil || name != "scrcpy-win64-v3.3.3.zip" || url == "" {
		t.Fatalf("unexpected asset match: %q %q %v", name, url, err)
	}

	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")
	cfg := DefaultConfig()
	cfg.DeviceIP = "192.168.0.50"
	cfg.DevicePort = 5555
	if err := SaveConfigToPath(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	loaded := LoadConfigFromPath(cfgPath)
	if loaded.DeviceIP != "192.168.0.50" || loaded.DevicePort != 5555 {
		t.Fatalf("config roundtrip mismatch: %+v", loaded)
	}

	// Test safe zip extraction
	zipPath := filepath.Join(tmp, "test.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create("scrcpy-win64-test/scrcpy.exe")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("fake-exe"))
	_ = zw.Close()
	_ = zf.Close()

	dest := filepath.Join(tmp, "out")
	if err := ExtractZipSafe(zipPath, dest); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(dest, "scrcpy-win64-test", "scrcpy.exe"))
	if err != nil || string(content) != "fake-exe" {
		t.Fatalf("unexpected extracted content: %q %v", string(content), err)
	}
}

func TestParseIncomingVoIPCallAndMerge(t *testing.T) {
	waRing := `NotificationRecord(0x111: pkg=com.whatsapp user=UserHandle{0} id=23: Notification(channel=call_1 flags=0x82 category=call actions=2))
      extras={
        android.title=String (Rahim Vai)
        android.text=String (Incoming voice call)
      }`
	info := ParseIncomingVoIPCall(waRing)
	if info.State != 1 || info.AppName != "WhatsApp" || info.Number != "Rahim Vai" {
		t.Fatalf("expected WhatsApp RINGING from Rahim Vai, got %+v", info)
	}

	waBizVideo := `NotificationRecord(0x222: pkg=com.whatsapp.w4b user=UserHandle{0} id=9: Notification(category=call actions=2))
      extras={
        android.title=SpannableString (Client Desk)
        android.text=String (Incoming video call)
      }`
	biz := ParseIncomingVoIPCall(waBizVideo)
	if biz.State != 1 || biz.AppName != "WhatsApp Business" || biz.Number != "Client Desk" {
		t.Fatalf("expected WhatsApp Business video call, got %+v", biz)
	}

	missed := `NotificationRecord(0x333: pkg=com.whatsapp: Notification(category=call))
      extras={
        android.title=String (Karim)
        android.text=String (Missed voice call)
      }`
	if m := ParseIncomingVoIPCall(missed); m.State != 0 {
		t.Fatalf("missed call must NOT trigger ringing, got %+v", m)
	}

	ongoing := `NotificationRecord(0x444: pkg=com.facebook.orca: Notification(category=call))
      extras={
        android.title=String (Sadia)
        android.text=String (Ongoing voice call)
      }`
	if o := ParseIncomingVoIPCall(ongoing); o.State != 2 || o.AppName != "Messenger" {
		t.Fatalf("expected ongoing Messenger call (state 2), got %+v", o)
	}

	simIdle := CallInfo{State: 0, Label: "Idle", AppName: "Phone"}
	merged := MergeCallInfo(simIdle, info)
	if merged.State != 1 || merged.AppName != "WhatsApp" {
		t.Fatalf("expected merged WhatsApp ringing, got %+v", merged)
	}
}

func TestCompareSemverAndUpdateManifest(t *testing.T) {
	if CompareSemver("1.1.0", "1.2.0") != -1 {
		t.Fatal("expected 1.1.0 < 1.2.0")
	}
	if CompareSemver("v1.2.0", "1.2.0") != 0 {
		t.Fatal("expected v1.2.0 == 1.2.0")
	}
	if CompareSemver("2.0.1", "1.9.9") != 1 {
		t.Fatal("expected 2.0.1 > 1.9.9")
	}

	rawSimple := []byte(`{"version":"1.2.0","url":"https://example.com/AndroidPCBridge.exe","sha256":"abc123","notes":"Bug fixes"}`)
	m1, err := ParseUpdateManifest(rawSimple)
	if err != nil || m1.Version != "1.2.0" || m1.SHA256 != "abc123" {
		t.Fatalf("unexpected simple manifest: %+v %v", m1, err)
	}

	rawGH := []byte(`{
		"tag_name": "v1.3.0",
		"body": "Call fix",
		"assets": [
			{"name": "README.md", "browser_download_url": "https://example.com/README.md"},
			{"name": "AndroidPCBridge.exe", "browser_download_url": "https://example.com/gh/AndroidPCBridge.exe"}
		]
	}`)
	m2, err := ParseUpdateManifest(rawGH)
	if err != nil || m2.Version != "1.3.0" || m2.URL != "https://example.com/gh/AndroidPCBridge.exe" {
		t.Fatalf("unexpected GH manifest: %+v %v", m2, err)
	}
}

func TestPerformancePresetsAndUHID(t *testing.T) {
	szU, brU, fpsU, lblU := ResolvePerformancePreset("ultra")
	if szU != 800 || brU != "1500K" || fpsU != 60 || lblU != "Ultra Smooth" {
		t.Fatalf("unexpected ultra preset: %d %s %d %s", szU, brU, fpsU, lblU)
	}
	sz, br, fps, lbl := ResolvePerformancePreset("smooth")
	if sz != 1024 || br != "2M" || fps != 60 || lbl != "Smooth (Wi-Fi)" {
		t.Fatalf("unexpected smooth preset: %d %s %d %s", sz, br, fps, lbl)
	}
	if NextPerformanceMode("ultra") != "smooth" || NextPerformanceMode("smooth") != "balanced" || NextPerformanceMode("balanced") != "hd" || NextPerformanceMode("hd") != "ultra" {
		t.Fatal("unexpected preset cycling order")
	}

	cfg := DefaultConfig()
	cfg.PerformanceMode = "smooth"
	cfg.UseUHIDMouse = true
	args := BuildScrcpyArgs("192.168.0.105:5555", cfg, false)
	want := map[string]bool{
		"--video-codec=h264": false,
		"--max-size=1024":    false,
		"--video-bit-rate=2M": false,
		"--mouse=uhid":       false,
		"--keyboard=uhid":    false,
	}
	for _, a := range args {
		if _, ok := want[a]; ok {
			want[a] = true
		}
	}
	for k, ok := range want {
		if !ok {
			t.Fatalf("expected flag %s in args %v", k, args)
		}
	}
}



