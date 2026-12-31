package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// AdbDevice describes one device line from `adb devices -l`.
type AdbDevice struct {
	Serial string
	State  string
	IsWifi bool
	Model  string
}

// CallInfo describes parsed telephony or VoIP (WhatsApp/Messenger/etc.) call state.
type CallInfo struct {
	State   int    // -1 unknown, 0 idle, 1 ringing, 2 offhook/in call
	Label   string // "Unknown", "Idle", "RINGING", "In Call"
	Number  string // incoming caller number or contact name if exposed by Android
	AppName string // "Phone" for SIM calls, or "WhatsApp", "Messenger", "Telegram", etc.
}

var (
	reWifiSerial = regexp.MustCompile(`^\d{1,3}(?:\.\d{1,3}){3}:\d+$`)
	reModel      = regexp.MustCompile(`model:(\S+)`)
	reIPv4Inet   = regexp.MustCompile(`inet\s+(\d{1,3}(?:\.\d{1,3}){3})/`)
	reIPv4Src    = regexp.MustCompile(`src\s+(\d{1,3}(?:\.\d{1,3}){3})`)
	reBattery    = regexp.MustCompile(`level:\s*(\d+)`)
	reCallState  = regexp.MustCompile(`mCallState=(\d)`)
	reCallNum    = regexp.MustCompile(`mCallIncomingNumber=([^\r\n]*)`)
	reIPPort     = regexp.MustCompile(`^(\d{1,3}(?:\.\d{1,3}){3})(?::(\d{1,5}))?$`)
	reNotifPkg   = regexp.MustCompile(`pkg=([a-zA-Z0-9._]+)`)
	reNotifExtra = regexp.MustCompile(`android\.(title|text)=(?:String|SpannableString|CharSequence)?\s*\(([^)]*)\)`)
)

var voipCallApps = map[string]string{
	"com.whatsapp":                 "WhatsApp",
	"com.whatsapp.w4b":             "WhatsApp Business",
	"com.facebook.orca":            "Messenger",
	"com.facebook.mlite":           "Messenger Lite",
	"org.telegram.messenger":       "Telegram",
	"org.telegram.messenger.web":   "Telegram",
	"com.imo.android.imoim":        "IMO",
	"com.viber.voip":               "Viber",
	"com.discord":                  "Discord",
}

func ParseAdbDevices(output string) []AdbDevice {
	var devices []AdbDevice
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		serial := parts[0]
		state := parts[1]
		isWifi := reWifiSerial.MatchString(serial) || strings.Contains(serial, "_adb-tls-connect._tcp")
		model := ""
		if m := reModel.FindStringSubmatch(line); len(m) == 2 {
			model = strings.ReplaceAll(m[1], "_", " ")
		}
		devices = append(devices, AdbDevice{
			Serial: serial,
			State:  state,
			IsWifi: isWifi,
			Model:  model,
		})
	}
	return devices
}

func ParseWifiIP(addrOutput, routeOutput string) string {
	if m := reIPv4Inet.FindStringSubmatch(addrOutput); len(m) == 2 {
		return m[1]
	}
	if m := reIPv4Src.FindStringSubmatch(routeOutput); len(m) == 2 {
		return m[1]
	}
	return ""
}

func ParseBatteryLevel(output string) (int, bool) {
	if m := reBattery.FindStringSubmatch(output); len(m) == 2 {
		v, err := strconv.Atoi(m[1])
		if err == nil && v >= 0 && v <= 100 {
			return v, true
		}
	}
	return 0, false
}

// ParseCallState handles single- and dual-SIM telephony registry output,
// prioritizing RINGING (1) over OFFHOOK (2) so call-waiting still triggers alerts.
func ParseCallState(output string) CallInfo {
	if strings.TrimSpace(output) == "" {
		return CallInfo{State: -1, Label: "Unknown"}
	}
	matches := reCallState.FindAllStringSubmatch(output, -1)
	if len(matches) == 0 {
		return CallInfo{State: -1, Label: "Unknown"}
	}
	state := 0
	for _, m := range matches {
		v, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if v == 1 {
			state = 1
			break
		}
		if v == 2 {
			state = 2
		}
	}

	number := ""
	for _, nm := range reCallNum.FindAllStringSubmatch(output, -1) {
		cand := strings.TrimSpace(nm[1])
		if cand != "" && !strings.EqualFold(cand, "null") && !strings.EqualFold(cand, "unknown") {
			number = cand
			break
		}
	}

	label := "Unknown"
	switch state {
	case 0:
		label = "Idle"
	case 1:
		label = "RINGING"
	case 2:
		label = "In Call"
	}
	return CallInfo{State: state, Label: label, Number: number, AppName: "Phone"}
}

// ParseIncomingVoIPCall inspects filtered `dumpsys notification --noredact` output
// for active incoming/ongoing CallStyle notifications from WhatsApp, Messenger, Telegram, etc.
func ParseIncomingVoIPCall(dump string) CallInfo {
	if strings.TrimSpace(dump) == "" || !strings.Contains(dump, "category=call") {
		return CallInfo{State: 0, Label: "Idle"}
	}

	// Split into notification chunks separated by grep's "--" or NotificationRecord(
	norm := strings.ReplaceAll(dump, "NotificationRecord(", "\n--CHUNK--\nNotificationRecord(")
	norm = strings.ReplaceAll(norm, "\n--\n", "\n--CHUNK--\n")
	chunks := strings.Split(norm, "--CHUNK--")

	best := CallInfo{State: 0, Label: "Idle"}
	for _, chunk := range chunks {
		if !strings.Contains(chunk, "category=call") {
			continue
		}
		pm := reNotifPkg.FindStringSubmatch(chunk)
		if len(pm) < 2 {
			continue
		}
		appName, ok := voipCallApps[pm[1]]
		if !ok {
			continue
		}

		title := ""
		text := ""
		for _, em := range reNotifExtra.FindAllStringSubmatch(chunk, -1) {
			key := em[1]
			val := strings.TrimSpace(em[2])
			if key == "title" && title == "" && val != "" && !strings.EqualFold(val, "null") {
				title = val
			} else if key == "text" && text == "" && val != "" && !strings.EqualFold(val, "null") {
				text = val
			}
		}

		tl := strings.ToLower(text)
		// Ignore missed, ended, or outgoing dialing notifications
		if strings.Contains(tl, "missed") || strings.Contains(tl, "ended") ||
			strings.Contains(tl, "declined") || strings.Contains(tl, "dialing") ||
			(strings.Contains(tl, "calling") && !strings.Contains(tl, "incoming")) {
			continue
		}

		if strings.Contains(tl, "ongoing") || strings.Contains(tl, "return to call") ||
			strings.Contains(tl, "active call") || strings.Contains(tl, "connected") {
			if best.State < 2 && best.State != 1 {
				best = CallInfo{State: 2, Label: "In Call", Number: title, AppName: appName}
			}
			continue
		}

		// Treat incoming call notifications (or active voice/video call without ongoing/missed) as RINGING
		if strings.Contains(tl, "incoming") ||
			strings.Contains(tl, "voice call") ||
			strings.Contains(tl, "video call") ||
			strings.Contains(tl, "audio call") ||
			tl == "" {
			return CallInfo{State: 1, Label: "RINGING", Number: title, AppName: appName}
		}
	}
	return best
}

// MergeCallInfo combines SIM telephony state and VoIP notification state,
// prioritizing RINGING (1) over In Call (2) over Idle (0).
func MergeCallInfo(sim, voip CallInfo) CallInfo {
	if voip.State == 1 {
		return voip
	}
	if sim.State == 1 {
		return sim
	}
	if voip.State == 2 {
		return voip
	}
	if sim.State == 2 {
		return sim
	}
	if sim.State == 0 || voip.State == 0 {
		return CallInfo{State: 0, Label: "Idle"}
	}
	return CallInfo{State: -1, Label: "Unknown"}
}

func ParseIPPort(input string, defaultPort int) (string, int, bool) {
	s := strings.TrimSpace(input)
	m := reIPPort.FindStringSubmatch(s)
	if len(m) < 2 {
		return "", 0, false
	}
	ip := m[1]
	port := defaultPort
	if port <= 0 {
		port = 5555
	}
	if len(m) >= 3 && m[2] != "" {
		p, err := strconv.Atoi(m[2])
		if err != nil || p < 1 || p > 65535 {
			return "", 0, false
		}
		port = p
	}
	return ip, port, true
}

// ResolvePerformancePreset returns (maxSize, bitRate, maxFPS, shortLabel) for a given mode.
func ResolvePerformancePreset(mode string) (int, string, int, string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "ultra":
		return 800, "1500K", 60, "Ultra Smooth"
	case "balanced":
		return 1280, "4M", 60, "Balanced"
	case "hd":
		return 1920, "8M", 60, "HD (USB/5GHz)"
	default:
		return 1024, "2M", 60, "Smooth (Wi-Fi)"
	}
}

func NextPerformanceMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "ultra":
		return "smooth"
	case "smooth":
		return "balanced"
	case "balanced":
		return "hd"
	default:
		return "ultra"
	}
}

func BuildScrcpyArgs(serial string, cfg BridgeConfig, forceNoAudio bool) []string {
	maxSize, bitRate, maxFPS, _ := ResolvePerformancePreset(cfg.PerformanceMode)
	if cfg.MaxFPS > 0 && cfg.MaxFPS < maxFPS {
		maxFPS = cfg.MaxFPS
	}
	args := []string{
		"-s", serial,
		"--window-title=My Android Phone",
		"--video-codec=h264",
		fmt.Sprintf("--max-size=%d", maxSize),
		fmt.Sprintf("--max-fps=%d", maxFPS),
		fmt.Sprintf("--video-bit-rate=%s", bitRate),
	}
	if cfg.StayAwake {
		args = append(args, "--stay-awake")
	}
	if cfg.TurnScreenOff {
		args = append(args, "--turn-screen-off")
	}
	if cfg.UseUHIDMouse {
		args = append(args, "--mouse=uhid", "--keyboard=uhid")
	}
	if cfg.EnableAudio && !forceNoAudio {
		args = append(args, "--audio-source=output")
	} else {
		args = append(args, "--no-audio")
	}
	return args
}

// FindScrcpyAssetURL picks the official Windows 64-bit zip from GitHub Releases API JSON.
func FindScrcpyAssetURL(releaseJSON []byte) (string, string, error) {
	var payload struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(releaseJSON, &payload); err != nil {
		return "", "", fmt.Errorf("invalid release JSON: %w", err)
	}
	for _, a := range payload.Assets {
		lower := strings.ToLower(a.Name)
		if strings.HasPrefix(lower, "scrcpy-win64-") && strings.HasSuffix(lower, ".zip") && a.BrowserDownloadURL != "" {
			return a.Name, a.BrowserDownloadURL, nil
		}
	}
	return "", "", errors.New("could not find scrcpy-win64-*.zip in latest release")
}

// ExtractZipSafe extracts zipPath into destDir while preventing Zip Slip traversal.
func ExtractZipSafe(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return err
	}

	for _, f := range r.File {
		targetPath := filepath.Join(cleanDest, f.Name)
		if !strings.HasPrefix(filepath.Clean(targetPath), cleanDest+string(os.PathSeparator)) &&
			filepath.Clean(targetPath) != cleanDest {
			return fmt.Errorf("illegal zip path: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// AppVersion is the current release version of AndroidPCBridge.exe.
const AppVersion = "1.2.2"

// UpdateManifest describes an available remote update for AndroidPCBridge.exe.
type UpdateManifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

func parseVersionParts(v string) [3]int {
	clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V"))
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}
	var out [3]int
	parts := strings.Split(clean, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

// CompareSemver returns -1 if a < b, 0 if equal, 1 if a > b.
func CompareSemver(a, b string) int {
	pa := parseVersionParts(a)
	pb := parseVersionParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

// ParseUpdateManifest parses either a simple version.json object or a GitHub Releases API latest JSON response.
func ParseUpdateManifest(data []byte) (UpdateManifest, error) {
	var simple UpdateManifest
	if err := json.Unmarshal(data, &simple); err == nil && simple.Version != "" && simple.URL != "" {
		simple.Version = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(simple.Version), "v"), "V")
		return simple, nil
	}

	var gh struct {
		TagName string `json:"tag_name"`
		Body    string `json:"body"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &gh); err != nil {
		return UpdateManifest{}, fmt.Errorf("invalid update manifest: %w", err)
	}
	if gh.TagName == "" {
		return UpdateManifest{}, errors.New("update manifest missing version/tag_name")
	}
	for _, a := range gh.Assets {
		if strings.EqualFold(a.Name, "AndroidPCBridge.exe") && a.BrowserDownloadURL != "" {
			return UpdateManifest{
				Version: strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(gh.TagName), "v"), "V"),
				URL:     a.BrowserDownloadURL,
				Notes:   strings.TrimSpace(gh.Body),
			}, nil
		}
	}
	return UpdateManifest{}, errors.New("update manifest missing AndroidPCBridge.exe download URL")
}

