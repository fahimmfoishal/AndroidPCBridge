//go:build windows

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	createNoWindow = 0x08000000

	sndAsync    = 0x0001
	sndNoDefault = 0x0002
	sndLoop     = 0x0008
	sndFilename = 0x00020000
	swShowNorm  = 1
	swRestore   = 9
)

var (
	winmm            = syscall.NewLazyDLL("winmm.dll")
	procPlaySoundW   = winmm.NewProc("PlaySoundW")
	shell32          = syscall.NewLazyDLL("shell32.dll")
	procShellExecW   = shell32.NewProc("ShellExecuteW")
	procEnumWindows  = user32.NewProc("EnumWindows")
	procGetWinTextW  = user32.NewProc("GetWindowTextW")
	procIsWinVisible = user32.NewProc("IsWindowVisible")
	procIsIconic     = user32.NewProc("IsIconic")
	procShowWindow   = user32.NewProc("ShowWindow")
	procSetFgWin     = user32.NewProc("SetForegroundWindow")
	procMessageBeep  = user32.NewProc("MessageBeep")
)

type ToolPaths struct {
	Scrcpy string
	Adb    string
}

func FindTools() ToolPaths {
	scrcpy := findTool("scrcpy")
	adb := findTool("adb")
	if adb == "" && scrcpy != "" {
		sib := filepath.Join(filepath.Dir(scrcpy), "adb.exe")
		if fileExists(sib) {
			adb = sib
		}
	}
	return ToolPaths{Scrcpy: scrcpy, Adb: adb}
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func findFileRecursive(root, target string, maxDepth int) string {
	if root == "" {
		return ""
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return ""
	}
	targetLower := strings.ToLower(target)
	found := ""
	baseDepth := strings.Count(filepath.Clean(root), string(os.PathSeparator))
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		depth := strings.Count(filepath.Clean(p), string(os.PathSeparator)) - baseDepth
		if d.IsDir() && depth > maxDepth {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.ToLower(d.Name()) == targetLower {
			found = p
			return io.EOF
		}
		return nil
	})
	return found
}

func findTool(name string) string {
	exeName := name + ".exe"

	// 1. PATH
	if p, err := exec.LookPath(exeName); err == nil && fileExists(p) {
		return p
	}

	// 2. Beside AndroidPCBridge.exe
	base := AppBaseDir()
	for _, sub := range []string{filepath.Join(base, "tools"), filepath.Join(base, "scrcpy"), base} {
		if p := findFileRecursive(sub, exeName, 2); p != "" {
			return p
		}
	}

	// 3. WinGet Packages directory
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData != "" {
		wgRoot := filepath.Join(localAppData, "Microsoft", "WinGet", "Packages")
		entries, err := os.ReadDir(wgRoot)
		if err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				ln := strings.ToLower(e.Name())
				if strings.HasPrefix(ln, "genymobile.scrcpy") || (name == "adb" && strings.HasPrefix(ln, "google.platformtools")) {
					if p := findFileRecursive(filepath.Join(wgRoot, e.Name()), exeName, 3); p != "" {
						return p
					}
				}
			}
		}
	}

	// 4. Common manual locations
	userProfile := os.Getenv("USERPROFILE")
	commonDirs := []string{
		filepath.Join(userProfile, "scrcpy"),
		`C:\scrcpy`,
		`C:\platform-tools`,
		filepath.Join(localAppData, "Android", "Sdk", "platform-tools"),
	}
	for _, dir := range commonDirs {
		if p := findFileRecursive(dir, exeName, 2); p != "" {
			return p
		}
	}

	// 5. Scoop / Chocolatey
	for _, p := range []string{
		filepath.Join(userProfile, "scoop", "shims", exeName),
		filepath.Join(`C:\ProgramData\chocolatey\bin`, exeName),
	} {
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func runHiddenCmd(exe string, args []string, timeout time.Duration) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", "timed out", errors.New("command timed out")
	}
	return strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()), err
}

func runAdb(adbPath string, timeout time.Duration, args ...string) (string, string, error) {
	return runHiddenCmd(adbPath, args, timeout)
}

func getAdbDevices(adbPath string) []AdbDevice {
	out, _, err := runAdb(adbPath, 4*time.Second, "devices", "-l")
	if err != nil {
		return nil
	}
	return ParseAdbDevices(out)
}

func getPhoneWifiIP(adbPath, serial string) string {
	out, _, err := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", "ip", "-f", "inet", "addr", "show", "wlan0")
	if err == nil {
		if ip := ParseWifiIP(out, ""); ip != "" {
			return ip
		}
	}
	out2, _, err2 := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", "ip", "route")
	if err2 == nil {
		return ParseWifiIP("", out2)
	}
	return ""
}

func getPhoneBattery(adbPath, serial string) (int, bool) {
	out, _, err := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", "dumpsys", "battery")
	if err != nil {
		return 0, false
	}
	return ParseBatteryLevel(out)
}

func getPhoneCallInfo(adbPath, serial string) CallInfo {
	// Filter on-device so only ~100 bytes cross Wi-Fi instead of the full telephony registry dump.
	cmd := "dumpsys telephony.registry 2>/dev/null | grep -E 'mCallState=|mCallIncomingNumber='"
	out, _, err := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return CallInfo{State: -1, Label: "Unknown"}
	}
	return ParseCallState(out)
}

func getVoIPCallInfo(adbPath, serial string) CallInfo {
	// Device-side grep keeps Wi-Fi traffic near zero when no call is active.
	cmd := "dumpsys notification --noredact 2>/dev/null | grep -E -B 1 -A 28 'category=call'"
	out, _, err := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return CallInfo{State: 0, Label: "Idle"}
	}
	return ParseIncomingVoIPCall(out)
}

func getCombinedCallInfo(adbPath, serial string, includeVoIP bool) CallInfo {
	sim := getPhoneCallInfo(adbPath, serial)
	if !includeVoIP {
		return sim
	}
	voip := getVoIPCallInfo(adbPath, serial)
	return MergeCallInfo(sim, voip)
}

func measureWifiPingMs(serial string) (int, bool) {
	if !reWifiSerial.MatchString(serial) {
		return 0, false
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", serial, 1200*time.Millisecond)
	if err != nil {
		return 0, false
	}
	_ = conn.Close()
	return int(time.Since(start).Milliseconds()), true
}

func sendPhoneKey(adbPath, serial, keyCode string) error {
	_, _, err := runAdb(adbPath, 3*time.Second, "-s", serial, "shell", "input", "keyevent", keyCode)
	return err
}

func resolveOrConnectDevice(adbPath string, cfg *BridgeConfig) (AdbDevice, bool, error) {
	_, _, _ = runAdb(adbPath, 8*time.Second, "start-server")
	devs := getAdbDevices(adbPath)
	var usb, wifi []AdbDevice
	for _, d := range devs {
		if d.State != "device" {
			continue
		}
		if d.IsWifi {
			wifi = append(wifi, d)
		} else {
			usb = append(usb, d)
		}
	}

	if cfg.PreferWifi && len(wifi) > 0 {
		return wifi[0], true, nil
	}

	// Try saved Wi-Fi IP:Port
	if cfg.PreferWifi && cfg.DeviceIP != "" {
		port := cfg.DevicePort
		if port <= 0 {
			port = 5555
		}
		target := fmt.Sprintf("%s:%d", cfg.DeviceIP, port)
		out, _, _ := runAdb(adbPath, 5*time.Second, "connect", target)
		if strings.Contains(out, "connected to") || strings.Contains(out, "already connected") {
			for _, d := range getAdbDevices(adbPath) {
				if d.Serial == target && d.State == "device" {
					return d, true, nil
				}
			}
		}
	}

	// If plugged via USB, optionally enable tcpip 5555 so next time is wireless
	if len(usb) > 0 {
		u := usb[0]
		if cfg.PreferWifi {
			if ip := getPhoneWifiIP(adbPath, u.Serial); ip != "" {
				_, _, _ = runAdb(adbPath, 4*time.Second, "-s", u.Serial, "tcpip", "5555")
				time.Sleep(1200 * time.Millisecond)
				target := ip + ":5555"
				out, _, _ := runAdb(adbPath, 5*time.Second, "connect", target)
				if strings.Contains(out, "connected to") || strings.Contains(out, "already connected") {
					cfg.DeviceIP = ip
					cfg.DevicePort = 5555
					cfg.DeviceSerial = target
					_ = SaveConfigToPath(ConfigFilePath(), *cfg)
					for _, d := range getAdbDevices(adbPath) {
						if d.Serial == target && d.State == "device" {
							return d, true, nil
						}
					}
				}
			}
		}
		return u, true, nil
	}

	if len(wifi) > 0 {
		return wifi[0], true, nil
	}

	for _, d := range devs {
		if d.State == "unauthorized" {
			return AdbDevice{}, false, errors.New("phone unauthorized: tap 'Allow USB debugging' on your phone")
		}
	}
	return AdbDevice{}, false, errors.New("no phone found: plug in USB once or click 'Pair Wi-Fi'")
}

func stopExistingScrcpy() {
	_, _, _ = runHiddenCmd("taskkill.exe", []string{"/F", "/IM", "scrcpy.exe"}, 3*time.Second)
	time.Sleep(250 * time.Millisecond)
}

func startScrcpy(scrcpyPath, serial string, cfg BridgeConfig) (*exec.Cmd, error) {
	// Prevent duplicate scrcpy streams from fighting over the phone encoder/Wi-Fi.
	stopExistingScrcpy()

	launch := func(c BridgeConfig, noAudio bool) (*exec.Cmd, error) {
		args := BuildScrcpyArgs(serial, c, noAudio)
		cmd := exec.Command(scrcpyPath, args...)
		cmd.Dir = filepath.Dir(scrcpyPath)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: createNoWindow,
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, nil
	}

	tryLaunch := func(c BridgeConfig, noAudio bool) (*exec.Cmd, error) {
		cmd, err := launch(c, noAudio)
		if err != nil {
			return nil, err
		}
		done := make(chan error, 1)
		go func() {
			done <- cmd.Wait()
		}()
		select {
		case waitErr := <-done:
			return cmd, waitErr
		case <-time.After(1600 * time.Millisecond):
			return cmd, nil
		}
	}

	cmd, err := tryLaunch(cfg, false)
	if err == nil {
		return cmd, nil
	}

	// Retry without audio for Android < 11 or restricted audio capture
	if cfg.EnableAudio {
		if cmd2, err2 := tryLaunch(cfg, true); err2 == nil {
			return cmd2, nil
		}
	}

	// Retry without UHID flags on devices/older scrcpy that reject them
	if cfg.UseUHIDMouse {
		fb := cfg
		fb.UseUHIDMouse = false
		return tryLaunch(fb, true)
	}

	return cmd, err
}

func shellOpen(target string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	tgt, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	r, _, callErr := procShellExecW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(tgt)), 0, 0, swShowNorm)
	if r <= 32 {
		return callErr
	}
	return nil
}

func isWhatsAppProtocolRegistered() bool {
	_, _, err := runHiddenCmd("reg.exe", []string{"query", `HKCR\whatsapp`}, 2*time.Second)
	return err == nil
}

func findChromiumBrowser() string {
	pf := os.Getenv("ProgramFiles")
	pfx86 := os.Getenv("ProgramFiles(x86)")
	lad := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		filepath.Join(pfx86, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pfx86, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(lad, "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}
	return ""
}

func openWhatsAppWebApp() bool {
	if browser := findChromiumBrowser(); browser != "" {
		cmd := exec.Command(browser, "--app=https://web.whatsapp.com", "--window-size=900,720")
		if err := cmd.Start(); err == nil {
			return true
		}
	}
	return shellOpen("https://web.whatsapp.com") == nil
}

func openWhatsAppDesktop() string {
	if isWhatsAppProtocolRegistered() {
		if err := shellOpen("whatsapp:"); err == nil {
			return "Opened WhatsApp Desktop (voice/video calls ready)."
		}
	}
	if openWhatsAppWebApp() {
		return "Opened WhatsApp Web App window (supports voice/video calls!)."
	}
	return "Could not open WhatsApp automatically."
}

func downloadAndInstallScrcpy(progress func(string)) (ToolPaths, error) {
	client := &http.Client{Timeout: 90 * time.Second}
	progress("Checking latest official scrcpy release...")
	req, err := http.NewRequest("GET", "https://api.github.com/repos/Genymobile/scrcpy/releases/latest", nil)
	if err != nil {
		return ToolPaths{}, err
	}
	req.Header.Set("User-Agent", "AndroidPCBridge/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return ToolPaths{}, fmt.Errorf("download check failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ToolPaths{}, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return ToolPaths{}, err
	}
	name, dlURL, err := FindScrcpyAssetURL(body)
	if err != nil {
		return ToolPaths{}, err
	}

	progress("Downloading " + name + "...")
	req2, err := http.NewRequest("GET", dlURL, nil)
	if err != nil {
		return ToolPaths{}, err
	}
	req2.Header.Set("User-Agent", "AndroidPCBridge/1.0")
	resp2, err := client.Do(req2)
	if err != nil {
		return ToolPaths{}, fmt.Errorf("zip download failed: %w", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 200 {
		return ToolPaths{}, fmt.Errorf("download returned HTTP %d", resp2.StatusCode)
	}

	tmpZip := filepath.Join(os.TempDir(), name)
	out, err := os.Create(tmpZip)
	if err != nil {
		return ToolPaths{}, err
	}
	_, copyErr := io.Copy(out, resp2.Body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpZip)
		return ToolPaths{}, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpZip)
		return ToolPaths{}, closeErr
	}

	destDir := filepath.Join(AppBaseDir(), "tools")
	progress("Extracting scrcpy + adb to tools folder...")
	if err := ExtractZipSafe(tmpZip, destDir); err != nil {
		_ = os.Remove(tmpZip)
		return ToolPaths{}, err
	}
	_ = os.Remove(tmpZip)

	tools := FindTools()
	if tools.Scrcpy == "" || tools.Adb == "" {
		return tools, errors.New("extracted archive did not contain scrcpy.exe and adb.exe")
	}
	progress("scrcpy + adb installed successfully!")
	return tools, nil
}

func installWhatsAppViaWinget() error {
	if _, err := exec.LookPath("winget"); err == nil {
		_, _, runErr := runHiddenCmd("winget", []string{
			"install", "--exact", "--id", "9NKSQGP7F2NH", "--source", "msstore",
			"--accept-package-agreements", "--accept-source-agreements",
		}, 180*time.Second)
		if runErr == nil {
			return nil
		}
	}
	return shellOpen("ms-windows-store://pdp/?ProductId=9NKSQGP7F2NH")
}

func createDesktopShortcut() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	workDir := filepath.Dir(exePath)
	esc := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
	ps := fmt.Sprintf(
		"$d=[Environment]::GetFolderPath('Desktop');$p=Join-Path $d 'Phone Connect.lnk';$w=New-Object -ComObject WScript.Shell;$s=$w.CreateShortcut($p);$s.TargetPath='%s';$s.Arguments='--connect';$s.WorkingDirectory='%s';$s.Description='1-Click Android Phone Connect (No Bluetooth)';$s.Save();Write-Output $p",
		esc(exePath), esc(workDir),
	)
	out, errOut, runErr := runHiddenCmd("powershell.exe", []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps}, 15*time.Second)
	if runErr != nil {
		return "", fmt.Errorf("%v %s", runErr, errOut)
	}
	return strings.TrimSpace(out), nil
}

func playRingSoundLoop() {
	wav := `C:\Windows\Media\Ring01.wav`
	if fileExists(wav) {
		p, err := syscall.UTF16PtrFromString(wav)
		if err == nil {
			_, _, _ = procPlaySoundW.Call(uintptr(unsafe.Pointer(p)), 0, sndFilename|sndAsync|sndLoop|sndNoDefault)
			return
		}
	}
	_, _, _ = procMessageBeep.Call(0x00000030)
}

func stopRingSound() {
	_, _, _ = procPlaySoundW.Call(0, 0, 0)
}

func findWindowByTitle(contains ...string) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		vis, _, _ := procIsWinVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		var buf [256]uint16
		n, _, _ := procGetWinTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 {
			return 1
		}
		title := strings.ToLower(syscall.UTF16ToString(buf[:n]))
		for _, sub := range contains {
			if strings.Contains(title, strings.ToLower(sub)) {
				found = hwnd
				return 0
			}
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}

func bringWindowByTitle(contains ...string) bool {
	found := findWindowByTitle(contains...)
	if found != 0 {
		ic, _, _ := procIsIconic.Call(found)
		if ic != 0 {
			_, _, _ = procShowWindow.Call(found, swRestore)
		}
		_, _, _ = procSetFgWin.Call(found)
		return true
	}
	return false
}

func bringScrcpyToFront() bool {
	return bringWindowByTitle("my android phone", "scrcpy")
}

func bringWhatsAppToFront() bool {
	return bringWindowByTitle("whatsapp")
}

func arrangeUnifiedWorkspace(mainWnd uintptr) string {
	var wa rect
	_, _, _ = procSystemParamsInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	totalW := wa.Right - wa.Left
	totalH := wa.Bottom - wa.Top
	if totalW <= 0 || totalH <= 0 {
		return "Could not read screen area."
	}

	phoneWnd := findWindowByTitle("my android phone", "scrcpy")
	waWnd := findWindowByTitle("whatsapp")
	procSetWinPos := user32.NewProc("SetWindowPos")
	const swpShowWindow = 0x0040

	bridgeW := int32(450)
	if bridgeW > totalW/3 {
		bridgeW = totalW / 3
	}

	if phoneWnd != 0 && waWnd != 0 {
		// Unified 3-pane desk: Phone Screen | WhatsApp Calls | Bridge Hub
		phoneW := totalW * 28 / 100
		if phoneW < 340 {
			phoneW = 340
		}
		waW := totalW - phoneW - bridgeW
		if waW < 420 {
			waW = 420
		}
		_, _, _ = procShowWindow.Call(phoneWnd, swRestore)
		_, _, _ = procSetWinPos.Call(phoneWnd, 0, uintptr(wa.Left), uintptr(wa.Top), uintptr(phoneW), uintptr(totalH), swpShowWindow)
		_, _, _ = procShowWindow.Call(waWnd, swRestore)
		_, _, _ = procSetWinPos.Call(waWnd, 0, uintptr(wa.Left+phoneW), uintptr(wa.Top), uintptr(waW), uintptr(totalH), swpShowWindow)
		_, _, _ = procSetWinPos.Call(mainWnd, 0, uintptr(wa.Left+phoneW+waW), uintptr(wa.Top), uintptr(bridgeW), uintptr(totalH), swpShowWindow)
		return "Unified view arranged: Phone + WhatsApp + Bridge!"
	}

	if phoneWnd != 0 {
		phoneW := totalW * 35 / 100
		if phoneW > 480 {
			phoneW = 480
		}
		_, _, _ = procShowWindow.Call(phoneWnd, swRestore)
		_, _, _ = procSetWinPos.Call(phoneWnd, 0, uintptr(wa.Left), uintptr(wa.Top), uintptr(phoneW), uintptr(totalH), swpShowWindow)
		_, _, _ = procSetWinPos.Call(mainWnd, 0, uintptr(wa.Left+phoneW), uintptr(wa.Top), uintptr(bridgeW), uintptr(totalH), swpShowWindow)
		return "Arranged Phone Screen beside Bridge!"
	}

	if waWnd != 0 {
		waW := totalW - bridgeW
		_, _, _ = procShowWindow.Call(waWnd, swRestore)
		_, _, _ = procSetWinPos.Call(waWnd, 0, uintptr(wa.Left), uintptr(wa.Top), uintptr(waW), uintptr(totalH), swpShowWindow)
		_, _, _ = procSetWinPos.Call(mainWnd, 0, uintptr(wa.Left+waW), uintptr(wa.Top), uintptr(bridgeW), uintptr(totalH), swpShowWindow)
		return "Arranged WhatsApp beside Bridge!"
	}

	return "Open Phone Screen or WhatsApp first, then click Arrange."
}

func checkForAppUpdate(updateURL string) (UpdateManifest, bool, error) {
	url := strings.TrimSpace(updateURL)
	if url == "" {
		return UpdateManifest{}, false, errors.New("no updateUrl configured in config.json")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return UpdateManifest{}, false, err
	}
	req.Header.Set("User-Agent", "AndroidPCBridge/"+AppVersion)
	resp, err := client.Do(req)
	if err != nil {
		return UpdateManifest{}, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return UpdateManifest{}, false, fmt.Errorf("update check returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return UpdateManifest{}, false, err
	}
	manifest, err := ParseUpdateManifest(data)
	if err != nil {
		return UpdateManifest{}, false, err
	}
	hasNewer := CompareSemver(AppVersion, manifest.Version) < 0
	return manifest, hasNewer, nil
}

func downloadAndApplySelfUpdate(manifest UpdateManifest, progress func(string)) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exeDir := filepath.Dir(exePath)
	newExePath := filepath.Join(exeDir, "AndroidPCBridge.new.exe")
	bakExePath := filepath.Join(exeDir, "AndroidPCBridge.exe.bak")
	swapBatPath := filepath.Join(exeDir, "_apply_update.bat")

	progress("Downloading update v" + manifest.Version + "...")
	client := &http.Client{Timeout: 120 * time.Second}
	req, err := http.NewRequest("GET", manifest.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "AndroidPCBridge/"+AppVersion)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(newExePath)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hasher), resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(newExePath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(newExePath)
		return closeErr
	}

	if want := strings.ToLower(strings.TrimSpace(manifest.SHA256)); want != "" {
		got := hex.EncodeToString(hasher.Sum(nil))
		if got != want {
			_ = os.Remove(newExePath)
			return fmt.Errorf("checksum mismatch (expected %s, got %s)", want[:12], got[:12])
		}
	}

	progress("Applying update v" + manifest.Version + " & restarting...")
	bat := fmt.Sprintf(
		"@echo off\r\nping 127.0.0.1 -n 3 > nul\r\nif exist \"%s\" del /f /q \"%s\"\r\nif exist \"%s\" move /y \"%s\" \"%s\" > nul\r\nmove /y \"%s\" \"%s\" > nul\r\nstart \"\" \"%s\"\r\ndel \"%%~f0\"\r\n",
		bakExePath, bakExePath,
		exePath, exePath, bakExePath,
		newExePath, exePath,
		exePath,
	)
	if err := os.WriteFile(swapBatPath, []byte(bat), 0o644); err != nil {
		return err
	}

	cmd := exec.Command("cmd.exe", "/c", swapBatPath)
	cmd.Dir = exeDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd.Start()
}

func setStartWithWindows(enable bool) error {
	const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	const valueName = "AndroidPCBridge"
	if !enable {
		_, _, err := runHiddenCmd("reg.exe", []string{"delete", runKey, "/v", valueName, "/f"}, 5*time.Second)
		// Ignore error if value does not exist
		if err != nil {
			return nil
		}
		return nil
	}
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	cmdValue := fmt.Sprintf(`"%s" --connect`, exePath)
	_, errOut, runErr := runHiddenCmd("reg.exe", []string{"add", runKey, "/v", valueName, "/t", "REG_SZ", "/d", cmdValue, "/f"}, 5*time.Second)
	if runErr != nil {
		return fmt.Errorf("%v %s", runErr, errOut)
	}
	return nil
}


