<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark-theme.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/logo-light-theme.svg">
  <img src="docs/logo-light-theme.svg" alt="zlib" width="260">
</picture>

Z-Library 命令行工具，你和 AI Agent 都能用。

<a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/heartleo/zlib" alt="Go version" height="20"/></a> <a href="https://github.com/heartleo/zlib/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/heartleo/zlib/ci.yml" alt="CI" height="20"/></a> <a href="https://github.com/heartleo/zlib/releases/latest"><img src="https://img.shields.io/github/v/release/heartleo/zlib" alt="Release" height="20"/></a> <a href="https://github.com/heartleo/zlib/releases"><img src="https://img.shields.io/github/downloads/heartleo/zlib/total" alt="Downloads" height="20"/></a> <a href="https://github.com/heartleo/zlib/pkgs/container/zlib"><img src="https://img.shields.io/badge/dynamic/regex?url=https://github.com/heartleo/zlib/pkgs/container/zlib&search=Total%20downloads.*%3F%3Ch3%5B%5E%3E%5D*%3E%5Cs*%28%5B0-9.,%5D%2B%5BKMB%5D%3F%29&flags=s&replace=%241&label=GHCR%20pulls&color=brightgreen" alt="GHCR Pulls" height="20"/></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="License" height="20"/></a> <a href="https://atomgit.com/heartleo/zlib"><img src="https://atomgit.com/heartleo/zlib/star/badge.svg" alt="AtomGit G-Star" height="20"/></a>

<a href="https://trendshift.io/repositories/135168" target="_blank" rel="noopener noreferrer">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://trendshift.io/api/badge/repositories/135168?theme=dark"/>
    <img src="https://trendshift.io/api/badge/repositories/135168" alt="heartleo/zlib | Trendshift" width="250" height="55"/>
  </picture>
</a>

[English](README.md) | 简体中文

[安装](#安装) · [快速开始](#快速开始) · [Web UI](#web-ui) · [Docker](#docker) · [终端](#终端) · [常用命令](#常用命令) · [Agent 接入](#agent-接入) · [文档](#文档)

</div>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/search.gif">
  <source media="(prefers-color-scheme: light)" srcset="docs/search-light.gif">
  <img src="docs/search.gif" width="100%" alt="终端搜书演示">
</picture>

## 功能

🔍 **搜索图书和论文** — 搜索书籍和论文，按年份、语言和格式筛选结果\
📚 **浏览** — 查看收藏、推荐、热门图书和下载历史\
📥 **下载** — 查看书籍详情，选择下载目录\
🖥️ **Web UI** — 在[浏览器](docs/web.md)中搜索、浏览、下载图书，并发送到 Kindle 或微信读书\
🐳 **Docker** — 用 [Docker Compose](docs/web.md#start-with-docker) 部署 Web UI 和 OPDS 书库\
📡 **OPDS 支持** — 在支持 [OPDS](docs/opds.md) 的阅读器上搜索、浏览和下载图书\
🖼️ **封面** — 在终端显示图书[封面](docs/covers.md)\
🏷️ **元数据** — 查询和修改电子书[元数据](docs/metadata.md)\
📖 **发送到 Kindle** — 将文件投递到你的 [Kindle 邮箱](docs/kindle.md)\
🌏 **导入微信读书** — 将图书导入你的[微信读书](docs/weread.md)书架\
🕒 **用量查看** — 查看每日下载配额\
🎨 **主题** — 切换配色\
🌐 **网络** — 检测可用镜像、信任[自建镜像](docs/configuration.md#your-own-mirrors)或配置代理\
🤖 **AI Agent 集成** — 通过 [Agent 插件](#agent-接入)接入 Claude Code、Codex 和 Grok

## 安装

macOS / Linux，使用 Homebrew：

```bash
brew install heartleo/tap/zlib-cli
```

> [!IMPORTANT]
> Homebrew formula 已从 `zlib` 改名为 **`zlib-cli`**。  
> 请使用上面的命令，安装后的命令仍然是 `zlib`。

macOS / Linux，使用安装脚本（安装到 `/usr/local/bin`，可能需要 `sudo`）：

```bash
curl -fsSL https://raw.githubusercontent.com/heartleo/zlib/main/install.sh | sh
```

Windows，使用 winget：

```powershell
winget install --id heartleo.zlib --exact
```

也可以从 [Releases](https://github.com/heartleo/zlib/releases/latest) 下载程序，
放入 `PATH` 目录。Go 安装、源码编译和更新方式见[安装指南](docs/installation.md)。

需要浏览器界面时，可[启动 Web UI](#web-ui) 或[用 Docker 部署](#docker)。

## 快速开始

使用前需要一个 Z-Library 账号。在终端里先检测当前网络可用的域名。

```sh
zlib doctor
```

选择一个可用域名（将下方示例 URL 替换为实际结果），运行后按提示输入邮箱和密码：

```sh
zlib login --domain https://z-lib.gd
zlib tui
```

按 `/`，选择 `/search`，输入书名、作者或 ISBN，按 `Ctrl+S` 搜索。
也可以直接输入 `/search dune` 后按 `Enter`。选中图书后按 `Enter`，确认后开始下载。

默认下载到当前目录，也可以在下载前选择其他目录。
登录状态保存在本地，后续直接运行 `zlib tui` 即可。

没有可用域名或登录失败时，参阅[排障指南](docs/troubleshooting.md)。
已有浏览器会话也可以通过[导入 Cookie](docs/troubleshooting.md#login-returns-authorization-failed)登录。

## Web UI

在浏览器里搜索、浏览、下载图书，并直接发送到 Kindle 或微信读书。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="web/screenshots/discover-zh-dark.jpg">
  <img src="web/screenshots/discover-zh-light.jpg" width="100%" alt="zlib 网页端发现页，展示搜索框和热门图书书架">
</picture>

- **直接下载或留存服务器**：直接下载到手机或电脑，或留一份在服务器上，后续重复下载与发送不再消耗额度。
- **搜索与书库管理**：浏览发现页书架，按格式、语言和年份筛选，对比收藏与下载历史找出尚未下载的图书。
- **发送到阅读器**：投递到 Kindle、微信扫码导入微信读书，或开启带独立密码的 OPDS 1.2 目录。
- **主题、诊断与快捷键**：切换亮暗配色，实时检测镜像，按 `Ctrl+K` 或 `Cmd+K` 打开命令面板。

使用内置 Web UI 的[发行版](https://github.com/heartleo/zlib/releases)或[从源码构建](docs/web.md#build-and-test)后，运行以下命令启动服务：

```sh
zlib serve
```

用 `zlib serve --port 18767` 指定端口，或用 `zlib serve --port 0` 自动选择空闲端口。

### 首次登录

1. 打开启动日志中的网址（默认 [127.0.0.1:18766](http://127.0.0.1:18766/)），粘贴日志里的一次性初始化令牌（请勿公开日志）。
2. 设置至少 12 位管理密码，按提示连接 Z-Library（默认沿用命令行登录状态）。
3. 按书名、作者或 ISBN 搜索，下载到设备、保存到服务器，或发送到 Kindle 与微信读书。

服务默认仅监听本机回环地址，远程访问前请配置 [HTTPS](docs/web.md#remote-access)。快捷键、存储目录与阅读器配置见 [Web UI 指南](docs/web.md)。

## Docker

用 Docker Compose 部署 Web UI 和 OPDS 书库，支持 `linux/amd64` 和 `linux/arm64`。

把 [compose.yaml](compose.yaml) 保存到单独目录，然后启动服务：

```sh
docker compose up -d --pull always
docker compose logs zlib
```

打开 [127.0.0.1:18765](http://127.0.0.1:18765/)，粘贴日志中的一次性初始化令牌，从[首次登录](#首次登录)第 2 步继续。

- **自定义配置**：默认拉取 `ghcr.io/heartleo/zlib:latest`。将 [.env.example](.env.example) 复制为私有的 `.env`，即可修改端口（`ZLIB_PORT`）、固定版本（`ZLIB_IMAGE`，不含 `v`），或配置代理（`ZLIB_PROXY`）和 Kindle 发信；修改后运行 `docker compose up -d` 生效。
- **升级与备份**：升级前先停止容器并备份 `data` 和 `downloads` 数据卷。切勿运行 `docker compose down -v`，该命令会删除两个数据卷。

[本地构建](docs/web.md#local-image)、[目录权限](docs/web.md#storage-and-permissions)、[升级与回滚](docs/web.md#back-up-upgrade-and-roll-back)和[镜像发布流程](docs/container-release.md)见 [Docker 指南](docs/web.md#start-with-docker)。

## 终端

`zlib tui` 打开一个常驻的终端界面。每个页面底部都会列出可用按键，
第一次使用记住下面这些就够了：

| 按键           | 作用                                             |
| -------------- | ------------------------------------------------ |
| `/`            | 打开命令列表：搜索、收藏、历史、账号、元数据、设置、主题 |
| `↑/↓` 或 `j/k` | 选择图书                                         |
| `←/→`          | 上一页或下一页结果                               |
| `Enter`        | 下载选中的图书（先确认）                         |
| `Ctrl+F`       | 修改当前搜索的查询词和过滤条件                   |
| `Esc`          | 返回                                             |
| `/quit`        | 退出                                             |

终端支持 Kitty graphics 或 Sixel 且不小于 100 列 × 20 行时，选中图书的卡片会显示封面；
其他终端仅显示文字（见[封面显示](docs/covers.md)）。`/meta` 会打开文件选择器，
在线查询所选电子书并支持写入前逐项确认，无需登录即可使用（见[电子书元数据](docs/metadata.md)）。

设置在 `/config` 下（网络、下载、搜索格式、元数据、Kindle、微信读书）。全部页面和按键见[终端界面说明](docs/tui.md)。

## 常用命令

运行 `zlib search` 打开搜索表单。带查询词时输出表格，加上 `--json` 则输出供脚本使用的 JSON。

默认搜索图书。查论文时加上 `--type article`，输入关键词、DOI 或 DOI 链接。在终端界面中，打开 `/search` 并选择 **Articles**。

```sh
zlib search "dune" --ext epub
zlib search "dune" --ext epub --json --count 10
zlib search --type article "10.1021/jp952903y"
```

| 操作                            | 命令                           |
| ------------------------------- | ------------------------------ |
| 浏览收藏                        | `zlib favorites`               |
| 浏览推荐                        | `zlib recommended`             |
| 浏览热门图书                    | `zlib most-popular`            |
| 浏览下载历史                    | `zlib history`                 |
| 查看账号与配额                  | `zlib profile`                 |
| 发送到 [Kindle](docs/kindle.md) | `zlib kindle send ./book.epub` |
| 导入[微信读书](docs/weread.md)  | `zlib weread import ./book.epub` |
| 查看文件的[元数据](docs/metadata.md) | `zlib meta book.epub` |
| 查询文件的元数据 | `zlib meta book.epub --fetch` |
| 修改文件的元数据 | `zlib meta book.epub -t "Dune" -a "Frank Herbert" --rename` |

下载时，将 `id:hash` 替换为结果中书籍的完整 `id`：

```sh
zlib download "id:hash"
```

运行 `zlib <command> --help` 查看参数。
过滤条件、分页和下载选项见[使用指南](docs/usage.md)。

## Agent 接入

可安装 Agent 插件，或直接注册 MCP 服务（`zlib mcp`）。插件同时包含 skills 和 MCP 服务。未安装 `zlib` 时，skills 会在首次使用时自动安装；MCP 服务则要求 `zlib` 已在 `PATH` 中。请自行运行 `zlib login` 登录，避免在对话中输入密码。

### Claude Code

安装插件：

```text
/plugin marketplace add heartleo/zlib
/plugin install zlib@zlib-plugin-cc
```

### Codex

安装插件：

```sh
codex plugin marketplace add heartleo/zlib
codex plugin add zlib@zlib
```

### Grok

安装插件：

```sh
grok plugin marketplace add heartleo/zlib
grok plugin install zlib --trust
```

### MCP 服务

把 `zlib mcp` 注册为本地 stdio 服务。需已安装 `zlib` 并完成登录：

```sh
# Claude Code
claude mcp add -s user zlib -- zlib mcp

# Codex
codex mcp add zlib -- zlib mcp

# Grok
grok mcp add zlib -- zlib mcp
```

在 `mcp` 后加上 `--read-only` 可禁用下载、删除历史、发送到 Kindle、导入微信读书和修改元数据。其他客户端、参数和工具列表见 [MCP 服务](docs/mcp.md)。

## 文档

| 指南                                | 内容                                |
| ----------------------------------- | ----------------------------------- |
| [安装指南](docs/installation.md)    | 安装方式、源码编译、`zlib update`   |
| [使用指南](docs/usage.md)           | 搜索、下载、收藏、历史              |
| [终端界面](docs/tui.md)             | 命令和快捷键                        |
| [封面显示](docs/covers.md)          | 支持的终端、限制和缓存              |
| [电子书元数据](docs/metadata.md)    | 查询来源、修改、重命名、支持的格式  |
| [配置指南](docs/configuration.md)   | 域名、代理、目录、配置路径          |
| [主题指南](docs/themes.md)          | 配色列表和预览操作                  |
| [Kindle](docs/kindle.md)            | SMTP 配置与发送                     |
| [微信读书](docs/weread.md)          | 扫码登录与导入书架                  |
| [MCP 服务](docs/mcp.md)             | `zlib mcp` 的客户端配置、参数和工具 |
| [Web UI](docs/web.md#use-the-library) | 首次登录、搜书、下载、发送与设置     |
| [Docker](docs/web.md#start-with-docker) | Compose 部署、代理、存储、备份与升级 |
| [OPDS 目录](docs/opds.md)           | 在阅读器应用中浏览和下载            |
| [排障指南](docs/troubleshooting.md) | 登录和网络问题                      |

遇到问题请在 [Issues](https://github.com/heartleo/zlib/issues) 提交
`zlib version`、操作系统、所用命令和报错信息，切勿附带密码、Cookie 或会话文件。
安全漏洞请按 [SECURITY.md](.github/SECURITY.md) 私下报告。

## Star History

<a href="https://www.star-history.com/?repos=heartleo%2Fzlib&type=date&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&legend=top-left" />
 </picture>
</a>
