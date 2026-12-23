<div align="center">

# 💬 CineChat

### [CineVec](https://github.com/Chillwinner/Cinevec) 官方微信 & QQ 离线聊天记录媒体导入插件

**零封号风险、零第三方依赖、零额外端口——像 CineGram 一样按群聊/好友会话浏览缩略图手动勾选导入，内置微信 `.dat` 自动解码，并自动提取前后相邻聊天上下文增强语义搜索。**

🌐 [English](README.md) · **简体中文** · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineChat?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineChat/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineChat/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineChat/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineChat?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineChat/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20纯标准库单二进制-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/全平台-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineChat/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 一键安装](#-安装与快速上手) • [✨ 核心亮点](#-核心亮点) • [📂 支持格式](#-支持的导出格式) • [⚙️ 配置说明](#️-配置项速查) • [🧱 架构原理](#-架构原理)

</div>

---

## ✨ 核心亮点

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🛡️ 100% 纯离线 · 零封号风险</h3>
      <p>不注入微信/QQ 进程、不挂钩协议、不登录任何机器人账号。<b>CineChat</b> 只读取你本地的聊天记录导出目录或 PC 缓存文件夹，彻底杜绝封号隐患。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🗂️ 群聊 / 好友会话分栏浏览 &amp; 手动勾选</h3>
      <p>与 <b>CineGram</b> 一致的原生体验：扫描目录后左侧自动列出所有群聊与好友会话及媒体计数，右侧流式展示 4 列缩略图，支持逐个勾选、全选未入库或按时间范围整群导入。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>💬 前后相邻消息上下文提取</h3>
      <p>导入每张图片/视频时，自动提取前后相邻文本消息（默认前后各 <b>1 条</b>，可在高级设置中调 <code>0–5</code> 条）写入语义描述，既能搜画面也能搜当时群里聊的话。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🔓 内置微信 <code>.dat</code> 异或自动解码</h3>
      <p>就算没有做结构化导出，直接指向微信 PC 端本地缓存文件夹也能自动识别单字节 XOR 密钥解码 <code>.dat</code> 图片（JPEG / PNG / GIF / BMP / WEBP）并生成预览图。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>💾 默认保留原文件到库（防断链）</h3>
      <p>微信/QQ 媒体没有云端外链播放地址，因此默认开启<b>「保留原文件到库」</b>，导入后删掉或移动临时导出文件夹也不影响 CineVec 内随时播放（工具栏可一键切换）。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🧩 纯 Go 标准库构建 · 零独立端口</h3>
      <p>单一零外部依赖 Go 1.27 二进制，通过 CineVec 插件中心一键安装，顶栏自动挂载原生 <code>CineChat</code> 标签页；无需常驻进程，闲时 <b>0 MB 内存</b>。</p>
    </td>
  </tr>
</table>

---

## 📂 支持的导出格式

| 平台 | 推荐配合导出工具 | 支持格式 | 保留的元数据 |
| :--- | :--- | :--- | :--- |
| **微信 (WeChat)** | [MemoTrace](https://github.com/LC044/WeChatMsg) / WeFlow | `JSON` / `JSONL` / `CSV` / `HTML` | 群名 / 好友名、发送人、时间戳、前后 ±N 条聊天上下文 |
| **QQ** | [qq-chat-exporter (QCE)](https://github.com/shuakami/qq-chat-exporter) / QQExporter | `JSON` / `JSONL` / `HTML` | 群名 / 好友名、发送人、时间戳、前后 ±N 条聊天上下文 |
| **本地缓存 / 文件夹** | 任意文件夹或微信 PC `FileStorage` | `.jpg` `.png` `.webp` `.gif` `.mp4` `.mov` `.mkv` + 微信 `.dat` | 按子目录分组、文件修改时间、SHA-256 去重 |

---

## 🚀 安装与快速上手

> **前置要求**：已运行 [CineVec](https://github.com/Chillwinner/Cinevec)（`v1.3+`，支持 Windows、macOS 与 Linux Docker）。

### ⚡ 方式 A：通过 CineVec 插件市场一键安装（推荐）

单一通用包自动适配 **Windows (`amd64`)**、**Linux / Docker (`amd64` / `arm64`)** 与 **macOS (`arm64` / `amd64`)**。

1. 打开 CineVec → 进入 **设置（Settings）→ 插件中心（Plugin Center）**。
2. 在仓库源输入框粘贴下方地址并点击 **添加仓库源（Add Source）**：
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineChat/main/registry.json
   ```
3. 在下方列表中点击 **CineChat** 的 **一键安装（Install）**。
4. 点击顶栏自动出现的 **CineChat** 标签 → 填入本地微信/QQ导出目录路径 → 点击 **扫描目录**。
5. 在左侧选择任意群聊/会话 → 点击 **浏览缩略图勾选** → 勾选想要的图片或视频 → 点击 **导入所选**（或一键 **导入全部**）。

### 📦 方式 B：离线手动上传 `.zip` 安装

1. 前往 [**GitHub Releases**](https://github.com/Chillwinner/CineChat/releases/latest) 下载 `cinechat-universal.zip`（全平台通用包）或对应单平台精简包（如 `cinechat-windows-amd64.zip`、`cinechat-linux-amd64.zip`）。
2. 在 CineVec **设置 → 插件中心** 点击 **导入本地 `.zip` 插件** 上传即可生效。

### 🛠️ 方式 C：从源码编译（Go 1.27+）

```bash
git clone https://github.com/Chillwinner/CineChat.git
cd CineChat
mkdir -p bin

# 以 Linux amd64 为例（零外部依赖）
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinechat-core-linux-amd64 ./cmd/cinechat-core
zip -r cinechat-local.zip manifest.json bin/
```

Windows PowerShell：
```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -ldflags="-s -w" -o bin\cinechat-core.exe .\cmd\cinechat-core
Compress-Archive -Path manifest.json, bin -DestinationPath cinechat-windows-amd64.zip -Force
```

---

## ⚙️ 配置项速查

开箱即用，进阶参数收纳在 **CineChat → 高级设置** 中：

| 配置项 | 默认值 | 说明 |
| :--- | :--- | :--- |
| **保留原文件到库** | `开启` | 将完整原图/原视频保存到 CineVec 存储，删掉导出目录仍可播放；也可在工具栏直接一键开关。 |
| **前后相邻上下文条数** | `1` | 自动拼接每条媒体前后相邻的文本消息数作为语义描述（`0` = 关闭，最大 `5`）。 |
| **最小图片体积过滤 (KB)** | `10` | 批量导入时自动过滤表情包与小图标（用户手动勾选的项目绝不会被跳过）。 |
| **默认附加标签** | *(空)* | 逗号分隔，导入时自动附带这些标签。 |
| **默认归入受保护空间** | `关闭` | 仅在解锁受保护空间后显示；勾选后导入的媒体自动标记为受保护。 |

---

## 🧱 架构原理

```mermaid
flowchart LR
    UI["CineVec 网页端\n(顶栏动态挂载 CineChat)"] -->|REST / 轮询| Host["CineVec 后端\n(Plugin Host 宿主)"]
    Host -->|"NDJSON stdin/stdout\n(自动签发隔离 Token)"| Core["cinechat-core\n(零依赖 Go 二进制)"]
    Core -->|"离线解析 + .dat 解码\n+ 前后 ±N 条上下文"| Disk["本地微信 / QQ 导出包\n或缓存目录"]
    Core -->|"Multipart 入库\n/api/v1/imports"| Host
```

---

## 🛡️ 隐私与合规说明

- **100% 本地私密运行**：所有聊天记录解析、`.dat` 解码与缩略图生成均在本地完成，不上传任何第三方服务器。
- **预览图零垃圾留存**：浏览会话时加载的缩略图仅驻留浏览器内存，刷新页面即释放。
- **合规声明**：本插件为中立的个人本地备份归档工具，请遵守当地法律法规与个人隐私规范。

---

## 📝 更新日志

### 2026/12/23（`v1.0.2`）
- **修复视频缩略图不显示**：浏览会话时新增视频缩略图生成（优先读取微信/QQ 同目录自带封面图，没有时自动调用本体传入的 `CINEVEC_FFMPEG_PATH` 或系统 `ffmpeg` 纯内存抽帧，不写临时文件）。

---

## 🤝 社区与致谢

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

本项目认可并支持 [**LINUX DO**](https://linux.do/) 社区的开源分享精神，感谢 [LINUX DO 社区](https://linux.do/) 为开发者提供优质的技术交流与开源分享平台。

---

<div align="center">

专为 [**CineVec**](https://github.com/Chillwinner/Cinevec) 打造 · 认可并支持 [**LINUX DO**](https://linux.do/) · 基于 [MIT License](LICENSE) 开源

</div>
