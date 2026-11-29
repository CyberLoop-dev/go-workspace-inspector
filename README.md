<div align="center">
<img src="https://capsule-render.vercel.app/api?type=waving&color=0:111827,50:0f766e,100:38bdf8&height=170&section=header&text=Go%20Workspace%20Inspector&fontSize=34&fontColor=ffffff&animation=fadeIn" width="100%" alt="Go Workspace Inspector animated header"/>
<img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=19&pause=900&color=38BDF8&center=true&vCenter=true&width=680&lines=Understand+go.work+modules+and+local+replacements" alt="Animated project tagline"/>
<p><img src="https://img.shields.io/github/license/CyberLoop-dev/go-workspace-inspector"/> <img src="https://img.shields.io/github/languages/top/CyberLoop-dev/go-workspace-inspector"/> <img src="https://img.shields.io/github/stars/CyberLoop-dev/go-workspace-inspector?style=social"/> <img src="https://img.shields.io/github/last-commit/CyberLoop-dev/go-workspace-inspector"/></p>
<img src="assets/mark.svg" width="112" alt="Go Workspace Inspector project mark"/>
</div>

## 🧭 Overview
A small Go CLI that reads a `go.work` file, lists `use` modules, checks their local `go.mod` files, and summarizes `replace` directives. It is read-only and does not run builds or change workspace files.

## ✨ Features
- 🧭 Lists modules declared by `use` directives, including block syntax.
- 📁 Resolves local module paths relative to the selected `go.work` file.
- 🔎 Reports missing module folders or missing `go.mod` files.
- 🔁 Summarizes local and version-based `replace` directives.
- 📄 Supports a JSON report for scripts.

## 🖥️ Demo
No hosted demo is configured. Run the project locally using the steps below.

## 🚀 Quick Start
1. Install Go 1.22 or newer.
2. Run `go run . ./path/to/go.work`.
3. Add `-json` for a machine-readable report.

## 🧰 Tech Stack
- Go 1.22+ standard library
- bufio, filepath, encoding/json

## 🗂️ Folder Structure
- `go.mod`
- `main.go`
- `main_test.go`

## 🛣️ Roadmap
- Add more documented edge-case examples.
- Improve machine-readable output and small workflow integrations.

## 🤝 Contributing
Issues and pull requests are welcome. Keep the examples deterministic and document any behavior changes.

## 📄 License
MIT. See [LICENSE](LICENSE).
<div align="center"><img src="https://capsule-render.vercel.app/api?type=waving&color=0:38bdf8,50:0f766e,100:111827&height=100&section=footer" width="100%" alt="Animated footer wave"/></div>
