# caOS-central

caOS 的 UI 系統，以 **Wails 3**（Go + WebView）打造的原生桌面應用。

> 在 Linux（開發機與 Raspberry Pi）上執行的 caOS 操作介面。

caOS-central 是 caOS 的使用者介面系統，由 Go 後端（Wails 3 原生視窗 + 嵌入式資源）與 Vue 3 + Vite + TypeScript 前端（`view/`）組成。舊的 Node.js + node-gtk 架構（`call/`）已移除。

## Prerequisites

caOS-central 需要 `Go >= 1.26` 與 `Wails 3 CLI`（`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`），Linux 建置另需 `libgtk-4-dev` 與 `libwebkitgtk-6.0-dev`，以及 `Node.js >= 18` 供前端建置。

## Get Started

安裝前端相依套件並填寫設定：

```bash
cp .env.sample .env     # 填入 CAOS_API_KEY 等設定
make frontend-install
```

開發（熱重載）：

```sh
make dev        # wails3 dev
```

生產建置：

```sh
make build      # wails3 build -> build/bin/caos-central
make run
```

## System Architecture

主要專案結構：

```plaintext
├── main.go                (Wails 3 進入點：embed view/dist、建立視窗)
├── wails.json             (Wails 3 專案設定，frontend 目錄為 view/)
├── go.mod                 (Go module)
├── internal
│   ├── config             (環境設定讀取，port 自舊 kernel/config)
│   ├── kernel             (啟動器：依環境變數啟用 server / daemon)
│   ├── api                (HTTP API handlers，port 自舊 server/api)
│   ├── caos               (caOS cloud API client，port 自舊 client/caos)
│   ├── daemon             (daemon unix socket client + HMAC，port 自舊 daemon/socket)
│   └── app                (Wails綁定服務：前端直接呼叫的方法)
├── view                   (前端，Vue 3 + Vite + TypeScript + Tailwind CSS 4)
│   └── src
│       ├── views          (首頁、選單、鬧鐘、家電控制等頁面)
│       ├── router         (前端路由)
│       └── store          (Pinia 狀態)
└── README.md
```

前端可透過 Wails 生成的 bindings 直接呼叫 `internal/app` 的方法（`GetState`、`GetWeather`、`ListDevices`、`PairDevice`、`GetDevice`、`SetDeviceState`、`DeleteDevice`），`ENABLE_SERVER=yes` 時另會啟動嵌入式 HTTP API（`/api/*`）供外部存取。

## Configuration

從系統環境變數或 `.env` 讀取設定（見 `.env.sample`）。常用環境變數：

- Base
  - `CAOS_API_KEY`: caOS API 金鑰（必填）。
  - `CAOS_BASE_URL`: caOS cloud API base URL。
  - `NODE_ENV` / `RUNTIME_ENV`: 環境描述。
- 模組啟用
  - `ENABLE_SERVER`: `yes` 啟動嵌入式 HTTP API（`/api/*`）。
  - `ENABLE_DAEMON`: `yes` 連線 daemon unix socket。
- HTTP 伺服器
  - `SERVER_HOST` / `SERVER_PORT`: 嵌入式 API 監聽位址（預設 `localhost:8000`）。
- 守護行程（daemon）
  - `DAEMON_UNIX_SOCKET_PATH` / `DAEMON_UNIX_SOCKET_SECRET`: unix socket 路徑與 HMAC 密鑰。

## Development Environment

熱重載開發：

```sh
make dev
```

## Production Environment

建置並執行：

```sh
make build
./build/bin/caos-central
```

## 授權

caOS-central 以 [MIT License](LICENSE) 授權。

> (c) 2023 [Star Inc.](https://starinc.xyz)
