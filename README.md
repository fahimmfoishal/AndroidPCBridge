# Android-PC Bridge (Windows 11 + Android — No Bluetooth)

A standalone native Windows 11 `.exe` (`PE32+ GUI x86-64`, zero runtime dependencies) to control your Android phone over Wi-Fi or USB with unified SIM & WhatsApp/VoIP call alerts and built-in **1-click auto-updates**.

## Download
- Latest release: [Releases → Latest](https://github.com/fahimmfoishal/AndroidPCBridge/releases/latest)
  - Direct `.exe`: [`AndroidPCBridge.exe`](https://github.com/fahimmfoishal/AndroidPCBridge/releases/latest/download/AndroidPCBridge.exe)
  - Zip pack (`.exe` + Bengali guide): [`AndroidPCBridge-EXE.zip`](https://github.com/fahimmfoishal/AndroidPCBridge/releases/latest/download/AndroidPCBridge-EXE.zip)

## Features
- **1-Click Wi-Fi / USB Connect** (no Bluetooth required)
- **Built-in `scrcpy` + `adb` Auto-Installer** (downloads official release directly into `tools\`)
- **Unified Call Alerts:** SIM/Phone, WhatsApp, WhatsApp Business, Messenger, Telegram, IMO, Viber, Discord
- **WhatsApp Desktop / Edge Web App Calling** (full PC mic & speaker support)
- **Side-by-Side Workspace** (`Arrange Unified View`)
- **Built-in Self-Updater (`Check Update`)**: Fetches [`version.json`](https://raw.githubusercontent.com/fahimmfoishal/AndroidPCBridge/main/version.json), verifies SHA-256, swaps `.exe` cleanly, and restarts automatically. Phone-side `scrcpy-server` syncs automatically on connect (no phone APK needed).

## Bengali Guide
See [README-EXE-BN.md](README-EXE-BN.md).
