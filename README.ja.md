<div align="center">

# 💬 CineChat

### [CineVec](https://github.com/Chillwinner/Cinevec) 公式 WeChat・QQ オフラインチャットメディア取り込みプラグイン

**アカウントBANリスクゼロ・外部依存ゼロ・追加ポートゼロ——グループ／トークごとにサムネイルを閲覧して手動選択インポート、WeChat `.dat` の自動デコードと前後メッセージ文脈の自動付与に対応。**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · **日本語** · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineChat?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineChat/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineChat/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineChat/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineChat?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineChat/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Zero--Dep%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

</div>

---

## ✨ 主な機能

- **100% オフライン・BANリスクゼロ**：WeChat / QQ のプロセスへのフックやプロトコル接続は一切行わず、ローカルのエクスポートフォルダまたはキャッシュフォルダのみを読み込みます。
- **グループ／トーク別ブラウザ＆手動選択**：CineGram と同じ UI で左側にグループ・友達一覧、右側に 4 列サムネイルを表示し、個別選択や期間指定の一括インポートが可能。
- **前後メッセージ文脈の自動付与**：画像・動画の前後のテキストメッセージ（デフォルト ±1 件、詳細設定で `0–5` 件調整可能）を自動抽出し、CineVec のセマンティック検索精度を高めます。
- **WeChat `.dat` XOR 自動デコード**：PC 版 WeChat のキャッシュフォルダを直接指定しても、`.dat` 画像を自動復号してプレビュー・取り込みできます。
- **原本保存がデフォルト ON**：エクスポートフォルダを削除・移動しても CineVec 上で再生できるよう、原本ファイルの保存が標準で有効です。

## 🚀 クイックスタート

1. **CineVec**（`v1.3+`）→ **Settings → Plugin Center & Marketplace** を開きます。
2. 以下のレジストリ URL を追加して **CineChat** をワンクリックインストールします：
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineChat/main/registry.json
   ```
3. 上部バーに現れた **CineChat** タブを開き、WeChat（MemoTrace / WeFlow）または QQ（qq-chat-exporter / QQExporter）のエクスポートフォルダを指定して **Scan** をクリックします。

## 🤝 コミュニティ

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

本プロジェクトは [**LINUX DO**](https://linux.do/) コミュニティのオープンソース共有精神に賛同・感謝します。

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · Supported by [**LINUX DO**](https://linux.do/) · [MIT License](LICENSE)

</div>
