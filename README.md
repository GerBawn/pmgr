# pmgr — 本机项目管理

菜单栏常驻应用 + 命令行 `pmgr`，用来查看、启动、停止本机开发项目。

**仓库：** https://github.com/GerBawn/pmgr

## 从 Release 安装（macOS）

1. 打开 [Releases](https://github.com/GerBawn/pmgr/releases)，下载最新的 `ProjectManager-*-macos.dmg`（或 `.zip`）
2. 打开 dmg，把 **ProjectManager** 拖到「应用程序」
3. 从「应用程序」启动「项目管理」——菜单栏会出现图标

### 未签名 / 未公证

Release 产物仅做 **ad-hoc 签名**，**未经 Apple 公证**。首次打开可能被 Gatekeeper 拦截：

- **推荐：** 右键点击应用 →「打开」→ 再确认「打开」
- 或：系统设置 → 隐私与安全性 → 点「仍要打开」

### 包内自带 CLI

`pmgr` 已打进 `ProjectManager.app/Contents/Resources/pmgr`（通用二进制：arm64 + amd64）。
菜单栏应用会优先调用这个路径，一般不必再单独装 CLI。

若要用命令行，可：

```bash
sudo cp /Applications/ProjectManager.app/Contents/Resources/pmgr /usr/local/bin/pmgr
```

当前 Release 面向 **macOS 13+**，应用主体为 **universal（arm64 + x86_64）**。

## 已定能力

- 自己写进程管理（不打包 PM2 / Node）
- 兼容 `project-manager.json` 与 PM2 ecosystem / 全局 PM2 列表
- 崩溃后自动拉起（`pmgr watch` / 菜单栏应用内嵌）
- 开机：登录启动应用后，只启动 `autostart: true` 的服务
- 退出菜单栏应用不停掉已运行项目

## 目录

- `cmd/pmgr`、`internal/*`：Go 实现的 CLI 与进程管理（Linux / macOS）
- `macos/ProjectManager`：SwiftUI 菜单栏应用（macOS 13+）
- `scripts/package-macos.sh`：在 macOS 上组装 `.app` / zip / dmg
- `assets/`：设计稿与图标

## 在本机构建 CLI

```bash
git clone https://github.com/GerBawn/pmgr.git
cd pmgr
go build -o bin/pmgr ./cmd/pmgr
export PATH="$PWD/bin:$PATH"
```

### 常用命令

```bash
pmgr add <项目目录>
pmgr list
pmgr status [项目|/服务]
pmgr start <项目[/服务]>
pmgr stop <项目[/服务]>
pmgr restart <项目[/服务]>
pmgr autostart <项目/服务> <on|off>
pmgr boot [--watch]
pmgr watch
pmgr json
```

数据目录默认 `~/.pmgr`（可用环境变量 `PMGR_HOME` 覆盖）。

### 项目配置 `project-manager.json`

```json
{
  "services": {
    "web": {
      "dev": "npm run dev",
      "start": "npm start",
      "stop": "可选",
      "reload": "可选",
      "port": 5173,
      "autostart": true
    }
  }
}
```

若目录已有 PM2 `ecosystem.config.*`，会直接读取，不再生成我们的配置。

## 本机构建菜单栏应用

需 macOS + Swift toolchain：

```bash
# 组装 .app（会交叉编译 universal pmgr，并 swift build）
./scripts/package-macos.sh
# 产物在 dist/ProjectManager.app 、.zip 、.dmg
```

开发调试也可：

```bash
cd macos/ProjectManager
swift build -c release
# 运行前请把 pmgr 放到 Bundle Resources，或设置 PMGR_BIN
```

## 设计稿

- `assets/menu-panel-v4.png`
- `assets/icon-draft-v2.png`
- `assets/icon-menubar.svg`
