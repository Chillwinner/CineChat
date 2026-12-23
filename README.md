<div align="center">

# 💬 CineChat

### Official Offline WeChat & QQ Chat Media Importer Plugin for [CineVec](https://github.com/Chillwinner/Cinevec)

**Zero ban risk, zero third-party dependencies, zero extra ports — browse exported WeChat & QQ chats by group/contact, decode `.dat` caches automatically, attach surrounding chat context, and import straight into CineVec 3D Cinema.**

🌐 **English** · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineChat?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineChat/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineChat/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineChat/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineChat?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineChat/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Zero--Dep%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/Platforms-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineChat/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 One-Click Install](#-installation--quick-start) • [✨ Features](#-key-features) • [📂 Supported Formats](#-supported-export-formats) • [⚙️ Configuration](#️-configuration-reference) • [🧱 Architecture](#-architecture)

</div>

---

## ✨ Key Features

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🛡️ 100% Offline · Zero Account Ban Risk</h3>
      <p>Never hooks into live WeChat/QQ processes, never injects DLLs, and never emulates chat protocols. <b>CineChat</b> only reads your local chat export directories or PC media cache folders — completely safe for your accounts.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🗂️ Group &amp; Contact Session Browser</h3>
      <p>Works just like <b>CineGram</b> inside CineVec: scan an export directory to see every group chat and direct conversation on the left, browse 4-column thumbnails on the right, pick specific photos/videos, or batch-import by date range.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>💬 Adjacent Chat Context Enrichment</h3>
      <p>Automatically attaches the surrounding text messages (default <b>±1 message</b>, configurable <code>0–5</code> in Advanced Settings) to each photo/video so CineVec can search by both visual content and what people said right before or after it.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🔓 Built-in WeChat <code>.dat</code> XOR Decoder</h3>
      <p>Point CineChat directly at a WeChat PC local cache folder and it automatically detects single-byte XOR keys to decode encrypted <code>.dat</code> images (JPEG / PNG / GIF / BMP / WEBP) and generate fast previews on the fly.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>💾 Safe Full-Copy Storage by Default</h3>
      <p>Because WeChat and QQ have no permanent web playback URLs, <b>Save Originals</b> is enabled by default — your imported photos and videos remain playable in CineVec even if you later clean up the temporary export folder.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🧩 Pure Go Stdlib · Zero Extra Ports</h3>
      <p>Compiled into a single zero-dependency Go 1.27 binary. Installs directly inside CineVec's Plugin Center, mounts a native <code>CineChat</code> tab in the top navigation bar, and uses <b>0 MB RAM</b> when idle.</p>
    </td>
  </tr>
</table>

---

## 📂 Supported Export Formats

| Platform | Recommended Export Tools | Supported Files | Preserved Metadata |
| :--- | :--- | :--- | :--- |
| **WeChat** | [MemoTrace](https://github.com/LC044/WeChatMsg) / WeFlow | `JSON` / `JSONL` / `CSV` / `HTML` | Group / Contact name, sender, timestamp, ±N adjacent messages |
| **QQ** | [qq-chat-exporter (QCE)](https://github.com/shuakami/qq-chat-exporter) / QQExporter | `JSON` / `JSONL` / `HTML` | Group / Contact name, sender, timestamp, ±N adjacent messages |
| **Local Cache / Folder** | Any folder or WeChat PC `FileStorage` | `.jpg` `.png` `.webp` `.gif` `.mp4` `.mov` `.mkv` + WeChat `.dat` | Subfolder grouping, file timestamp, SHA-256 deduplication |

---

## 🚀 Installation & Quick Start

> **Prerequisite**: A running [CineVec](https://github.com/Chillwinner/Cinevec) instance (`v2.3+`, Docker or local install on Windows, macOS, or Linux).

### ⚡ Option A: One-Click Marketplace Install (Recommended)

Works automatically on **Windows (`amd64`)**, **Linux / Docker (`amd64` & `arm64`)**, and **macOS (`arm64` & `amd64`)**.

1. Open CineVec → go to **Settings → Plugin Center & Marketplace**.
2. Paste this registry URL into **Add plugin registry URL** and click **Add Source**:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineChat/main/registry.json
   ```
3. Click **Install** on the **CineChat** card.
4. Click the newly mounted **CineChat** tab in the top bar → enter your local WeChat/QQ export folder path → click **Scan**.
5. Pick any group/chat on the left → click **Browse & Pick** → select photos/videos and click **Import Selected** (or **Import All**).

### 📦 Option B: Offline / Manual `.zip` Upload

1. Download either `cinechat-universal.zip` (all 5 platforms) or your platform-specific `.zip` (e.g. `cinechat-windows-amd64.zip`, `cinechat-linux-amd64.zip`) from [**GitHub Releases**](https://github.com/Chillwinner/CineChat/releases/latest).
2. Open CineVec → **Settings → Plugin Center** → click **Install Local `.zip`** and select the file.

### 🛠️ Option C: Build from Source (Go 1.27+)

```bash
git clone https://github.com/Chillwinner/CineChat.git
cd CineChat
mkdir -p bin

# Build for Linux amd64 (zero external dependencies)
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinechat-core-linux-amd64 ./cmd/cinechat-core
zip -r cinechat-local.zip manifest.json bin/
```

For Windows (`PowerShell`):
```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -ldflags="-s -w" -o bin\cinechat-core.exe .\cmd\cinechat-core
Compress-Archive -Path manifest.json, bin -DestinationPath cinechat-windows-amd64.zip -Force
```

---

## ⚙️ Configuration Reference

All options work out of the box and can be adjusted under **CineChat → Advanced**:

| Setting | Default | Description |
| :--- | :--- | :--- |
| **Store Original Files** | `On` | Saves full original photos & videos into CineVec storage so media stays playable after removing the export folder. Also toggleable directly in the toolbar. |
| **Adjacent Context Messages** | `1` | Number of neighboring text messages before and after each media item to attach as semantic context (`0` = off, max `5`). |
| **Minimum Image Size (KB)** | `10` | Automatically skips tiny stickers and icons during bulk import (manually selected items are never skipped). |
| **Default Tags** | *(empty)* | Comma-separated tags automatically attached to every imported item. |
| **Protected Space** | `Off` | Visible only when CineVec Protected Space is unlocked; marks imported media as protected by default. |

---

## 🧱 Architecture

```mermaid
flowchart LR
    UI["CineVec Web UI\n(Mounted CineChat Tab)"] -->|REST / Polling| Host["CineVec Backend\n(Plugin Host Service)"]
    Host -->|"NDJSON stdin/stdout\n(Scoped API Token)"| Core["cinechat-core\n(Zero-Dep Go Binary)"]
    Core -->|"Offline Read + .dat XOR\n+ ±N Context Extraction"| Disk["Local WeChat / QQ Export\nor Cache Folder"]
    Core -->|"Multipart Upload\n/api/v1/imports"| Host
```

- **Zero extra ports & zero daemon**: Invoked on demand by CineVec's Plugin Host over `stdin`/`stdout` NDJSON; exits immediately when finished.
- **Content-hash deduplication**: Tracks SHA-256 content hashes so re-scanning or overlapping exports never create duplicate library entries.

---

## 🛡️ Privacy & Compliance

- **100% Local-First**: All chat parsing, `.dat` decoding, and thumbnail generation happen strictly on your own machine. Zero network egress outside your local CineVec instance.
- **Zero Persistent Preview Clutter**: Browsed thumbnails live strictly in browser memory and disappear when you refresh the page.
- **Compliance**: CineChat is a neutral personal archive utility for your own exported chat backups. Users are responsible for complying with applicable laws and privacy rules.

---

## 📝 Changelog

### 2026/12/23 (`v1.0.2`)
- **Fixed video preview thumbnails**: Added video thumbnail generation in the browse grid (checks sibling cover images in WeChat/QQ caches first, then extracts a single JPEG frame via `CINEVEC_FFMPEG_PATH` / system `ffmpeg` in memory without writing temp files).

---

## 🤝 Community & Acknowledgments

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

This project endorses and supports the open-source sharing spirit of the [**LINUX DO**](https://linux.do/) community.

---

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · Supported by [**LINUX DO**](https://linux.do/) · Released under the [MIT License](LICENSE)

</div>
