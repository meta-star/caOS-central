# caOS-central（Wails 3 + Go + Vue 3 前端）

- Session 啟動時先透過 `mcp_schwi` 向休比（Schwi）索取長期記憶（note_list / note_search / chat_with_schwi），確認全域規則與專案慣例。

- 語言：回覆與文件一律**台灣正體中文**，嚴禁簡體中文與中國用語。
- README 採 asuna 格式（標題＋標語、Prerequisites、Get Started、System Architecture 樹狀圖、Configuration、Development／Production、MIT + Star Inc. 版權行）。
- 架構：Wails 3（Go 後端 `main.go` + `internal/`，前端 `frontend/` Vue3+TS+Vite+Tailwind4）。舊 Node.js/node-gtk 架構已移除，勿提及舊名稱。
- 建置：`make build` → `bin/caos-central`（需 wails3 CLI、gtk4/webkitgtk-6.0、node 24）。
- Git 作者：2024-01-01 前為 `SuperSonic <supersonic@livemail.tw>`，之後為 `不知火 Shiranui <supersonic@livemail.tw>`；分支用 `feat/<topic>`。
- 倉庫：git@github.com:meta-star/caOS-central.git
