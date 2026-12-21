<div align="center">

# 💬 CineChat

### Plugin Oficial de Importación Offline de WeChat y QQ para [CineVec](https://github.com/Chillwinner/Cinevec)

**Cero riesgo de baneo, cero dependencias externas, cero puertos adicionales — explora tus chats exportados de WeChat y QQ por grupo o contacto, decodifica `.dat` automáticamente, adjunta el contexto de mensajes cercanos e importa directamente a CineVec.**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · **Español**

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineChat?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineChat/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineChat/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineChat/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineChat?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineChat/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Zero--Dep%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

</div>

---

## ✨ Características Principales

- **100% Offline · Cero Riesgo de Baneo**: Nunca se conecta a procesos activos ni emula protocolos; solo lee tus copias locales exportadas o carpetas de caché.
- **Navegador por Grupo y Contacto**: Igual que CineGram: lista de chats a la izquierda, miniaturas en 4 columnas a la derecha, selección manual o importación masiva por rango de fechas.
- **Contexto de Mensajes Adyacentes**: Adjunta automáticamente los mensajes de texto anteriores y posteriores (por defecto ±1, configurable `0–5`) para enriquecer la búsqueda semántica en CineVec.
- **Decodificador `.dat` de WeChat integrado**: Detecta y decodifica automáticamente imágenes `.dat` cifradas con XOR en carpetas de caché local de WeChat PC.
- **Copia Segura de Originales por Defecto**: Conserva los archivos originales dentro del almacenamiento de CineVec para que sigan reproduciéndose incluso si eliminas la carpeta exportada.

## 🚀 Inicio Rápido

1. Abre **CineVec** (`v2.3+`) → **Settings → Plugin Center & Marketplace**.
2. Añade esta URL de registro e instala **CineChat** con un clic:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineChat/main/registry.json
   ```
3. Abre la pestaña **CineChat** en la barra superior, indica tu carpeta exportada de WeChat (MemoTrace / WeFlow) o QQ (qq-chat-exporter / QQExporter) y pulsa **Scan**.

## 🤝 Comunidad

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

Este proyecto apoya el espíritu de código abierto de la comunidad [**LINUX DO**](https://linux.do/).

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · Supported by [**LINUX DO**](https://linux.do/) · [MIT License](LICENSE)

</div>
