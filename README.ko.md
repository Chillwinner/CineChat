<div align="center">

# 💬 CineChat

### [CineVec](https://github.com/Chillwinner/Cinevec) 공식 위챗(WeChat) & QQ 오프라인 채팅 미디어 임포터 플러그인

**계정 정지 위험 제로 · 외부 의존성 제로 · 추가 포트 제로 — 그룹/대화방별로 썸네일을 탐색해 원하는 사진·영상만 선택 임포트하고, 위챗 `.dat` 자동 복호화 및 앞뒤 대화 문맥을 함께 저장합니다.**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · **한국어** · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineChat?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineChat/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineChat/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineChat/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineChat?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineChat/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Zero--Dep%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

</div>

---

## ✨ 주요 기능

- **100% 오프라인 · 계정 정지 위험 제로**: 프로세스 후킹이나 프로토콜 접속 없이 로컬 내보내기 폴더 또는 PC 캐시 폴더만 안전하게 읽습니다.
- **그룹 / 대화방별 탐색 & 선택 임포트**: CineGram과 동일한 인터페이스로 왼쪽에서 대화방을 고르고 오른쪽 4열 썸네일에서 원하는 미디어만 골라 가져올 수 있습니다.
- **앞뒤 인접 메시지 문맥 자동 첨부**: 각 사진/영상 앞뒤 텍스트 메시지(기본 ±1개, 고급 설정에서 `0–5`개 조절 가능)를 자동으로 첨부해 검색 정확도를 높입니다.
- **위챗 `.dat` XOR 자동 복호화**: PC 위챗 캐시 폴더의 암호화된 `.dat` 이미지도 자동 판별해 복호화 및 미리보기를 지원합니다.
- **원본 파일 보관 기본 활성화**: 임시 내보내기 폴더를 삭제해도 CineVec에서 계속 재생할 수 있도록 원본 저장이 기본 켜져 있습니다.

## 🚀 빠른 시작

1. **CineVec**(`v1.3+`) → **Settings → Plugin Center & Marketplace**로 이동합니다.
2. 아래 레지스트리 URL을 추가하고 **CineChat**을 원클릭 설치합니다:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineChat/main/registry.json
   ```
3. 상단 바의 **CineChat** 탭에서 위챗(MemoTrace / WeFlow) 또는 QQ(qq-chat-exporter / QQExporter) 내보내기 경로를 입력하고 **Scan**을 클릭합니다.

## 🤝 커뮤니티

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

본 프로젝트는 [**LINUX DO**](https://linux.do/) 커뮤니티의 오픈소스 공유 정신을 지지합니다.

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · Supported by [**LINUX DO**](https://linux.do/) · [MIT License](LICENSE)

</div>
