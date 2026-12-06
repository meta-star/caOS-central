# caos_interface.machine

caOS 的 UI 系統，整合前端介面與後端服務。

> 又稱 index.linux —— 在一般 Linux 開發機與 Raspberry Pi 上都能執行的 caOS 操作介面。

caos_interface.machine 是 caOS 的使用者介面系統，由 Vue 3 + Vite 前端（`view/`）與 Node.js + Express 後端（`call/`）組成。後端可依需求啟用 HTTP API 服務、Unix Socket 守護行程與 node-gtk 瀏覽器視窗，前端則提供選單、首頁與自動化裝置配對／控制等頁面。

## Prerequisites

caos_interface.machine 需要 `Node.js >= 16`。

開發環境建議使用 Debian Linux，生產環境則目標為 Raspberry Pi 3（Alpine Linux）。兩者皆需 node-gtk 的相關系統套件：

- Debian: `libcairo2-dev`、`libgirepository1.0-dev`、`build-essential` 等。
- Alpine Linux: `gtk+3.0-dev`、`webkit2gtk-dev`。

可直接執行對應的 bootstrap 腳本完成環境初始化（見下方）。

## Get Started

初始化環境：

```bash
# 開發環境（Debian Linux）
sudo ./bootstrap.dev.sh

# 生產環境（Raspberry Pi 3 + Alpine Linux）
sudo ./bootstrap.rpi.sh
```

安裝相依套件：

```sh
cd view && npm install
cd ../call && npm install
```

開發（熱重載）：

```sh
make view-dev   # 前端開發伺服器
make call-dev   # 後端開發伺服器
```

生產建置：

```sh
make target     # 建置前端並併入 dist/
cd dist && npm start
```

## System Architecture

主要專案結構：

```plaintext
├── Makefile               (建置與開發指令)
├── bootstrap.dev.sh       (開發環境初始化腳本，Debian)
├── bootstrap.rpi.sh       (生產環境初始化腳本，Raspberry Pi + Alpine Linux)
├── call                   (後端服務，Node.js + Express)
│   ├── app.js             (進入點：載入 kernel 與啟用的模組)
│   └── src
│       ├── kernel         (核心初始化)
│       ├── daemon         (Unix Socket 守護行程，可選)
│       ├── server         (HTTP API 服務)
│       └── browser        (node-gtk 瀏覽器視窗，可選)
└── view                   (前端介面，Vue 3 + Vite + Tailwind CSS)
    └── src
        ├── views          (選單、首頁、自動化裝置等頁面)
        ├── router         (前端路由)
        └── store          (Pinia 狀態)
```

後端依環境變數啟用模組（`ENABLE_SERVER` / `ENABLE_DAEMON` / `ENABLE_BROWSER`），未啟用的模組不會載入。

## Configuration

後端從環境變數讀取設定，複製 `call/.env.sample` 為 `.env` 後修改。常用環境變數：

- Base
  - `CAOS_API_KEY`: caOS API 金鑰（必填）。
  - `SERVER_HOST` / `SERVER_PORT`: HTTP 服務監聽位址（預設 `localhost:8000`）。
  - `CAOS_DEV`: 設為 `1` 時顯示開發模式警告。
- 模組啟用
  - `ENABLE_SERVER`: `yes` 啟用 HTTP API 服務。
  - `ENABLE_DAEMON`: `yes` 啟用 Unix Socket 守護行程。
  - `ENABLE_BROWSER`: `yes` 啟用 node-gtk 瀏覽器視窗。
- 守護行程（daemon）
  - `DAEMON_UNIX_SOCKET_PATH`: Unix Socket 路徑。
  - `DAEMON_UNIX_SOCKET_SECRET`: Unix Socket 存取密鑰。
- 開發代理
  - `VIEW_DEV_URL`: 前端開發伺服器位址（開發模式代理用，如 `http://localhost:5173`）。

## Development Environment

熱重載開發：

```sh
make view-dev   # 前端（Vite dev server）
make call-dev   # 後端（nodemon）
```

## Production Environment

建置並啟動服務：

```sh
make target
cd dist && npm start
```

## License

caos_interface.machine 以 [MIT License](LICENSE) 授權。

> (c) 2023 [Star Inc.](https://starinc.xyz)
