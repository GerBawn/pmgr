# pmgr — 本机项目管理

菜单栏常驻应用 + 命令行 `pmgr`，用来查看、启动、停止本机开发项目。

**仓库：** https://github.com/GerBawn/pmgr

## 安装（macOS）

### 推荐：pkg（应用 + 命令行一起装好）

1. 打开 [Releases](https://github.com/GerBawn/pmgr/releases)，下载最新的 `ProjectManager-*-macos.pkg`
2. 双击安装；应用会放到「应用程序」
3. 安装脚本会把应用内的 `pmgr` **链接**到 `/usr/local/bin/pmgr`
   - 若 `/usr/local/bin` 不存在，会创建
   - 若 `/usr/local/bin/pmgr` 已存在且不是指向本应用这份命令行，**不覆盖**
4. 从「应用程序」启动「项目管理」；终端可直接执行 `pmgr`

### 或：zip（仅应用）

1. 下载 `ProjectManager-*-macos.zip`
2. 解压后把 **ProjectManager** 拖到「应用程序」
3. 从「应用程序」启动「项目管理」

zip **不会**把 `pmgr` 放进 PATH。需要命令行时：

```bash
sudo ln -s /Applications/ProjectManager.app/Contents/Resources/pmgr /usr/local/bin/pmgr
```

> 说明：从下一版起 Release 只发布 pkg 和 zip。已发布的 v0.1.1 仍保留当时的 dmg，可继续下载，但之后不会再生成。

### Homebrew（不另建 tap 仓库）

cask 放在本仓库 `Casks/project-manager.rb`。先 tap 完整 URL，再安装：

```bash
brew tap gerbawn/pmgr https://github.com/GerBawn/pmgr
brew install --cask gerbawn/pmgr/project-manager
```

使用完全限定名安装时，Homebrew 会信任该 cask。若要用短名 `project-manager`，先信任再装：

```bash
brew trust --cask gerbawn/pmgr/project-manager
brew install --cask project-manager
```

说明见 [Tap Trust](https://docs.brew.sh/Tap-Trust)。cask 会安装 `ProjectManager.app`，并用 `binary` 把 `Contents/Resources/pmgr` 链到 Homebrew 的 `bin`（一般是 `/opt/homebrew/bin/pmgr`）。

发布新版本后，请更新 `Casks/project-manager.rb` 里对应 zip 的 `sha256`：

```bash
shasum -a 256 ProjectManager-<version>-macos.zip
```

### 未签名 / 未公证

Release 产物仅做 **ad-hoc 签名**，**未经 Apple 公证**。首次打开可能被 Gatekeeper 拦截：

- **推荐：** 右键点击应用 →「打开」→ 再确认「打开」
- 或：系统设置 → 隐私与安全性 → 点「仍要打开」

若提示「已损坏，无法打开」：

```bash
xattr -dr com.apple.quarantine /Applications/ProjectManager.app
```

当前 Release 面向 **macOS 13+**，应用主体为 **universal（arm64 + x86_64）**。CLI 在 `ProjectManager.app/Contents/Resources/pmgr`。

## 已定能力

- 自己写进程管理（不打包 PM2 / Node）
- 兼容 `project-manager.json` 与 PM2 ecosystem / 全局 PM2 列表
- 崩溃后自动拉起（`pmgr watch` / 菜单栏应用内嵌）
- 开机：登录启动应用后，只启动 `autostart: true` 的服务
- 退出菜单栏应用不停掉已运行项目

## 目录

- `cmd/pmgr`、`internal/*`：Go 实现的 CLI 与进程管理（Linux / macOS）
- `macos/ProjectManager`：SwiftUI 菜单栏应用（macOS 13+）
- `scripts/package-macos.sh`：在 macOS 上组装 `.app` / zip / pkg
- `scripts/pkg/postinstall`：pkg 安装后把 `pmgr` 链到 `/usr/local/bin`
- `Casks/project-manager.rb`：Homebrew cask（本仓库内，无需另建 tap）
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
# 组装 .app / zip / pkg（会交叉编译 universal pmgr，并 swift build）
./scripts/package-macos.sh
# 产物在 dist/ProjectManager.app 、.zip 、.pkg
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
