<div align="center">
<img src="assets/jameclaw-banner.png" alt="JameClaw" width="720">

<h1>Your AI agent for fancy jobs</h1>

<h3>Web Console · TUI Launcher · Multi-Channel Gateway</h3>
  <p>
    <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go&logoColor=white" alt="Go">
    <img src="https://img.shields.io/badge/Arch-x86__64%2C%20ARM64%2C%20MIPS%2C%20RISC--V%2C%20LoongArch-blue" alt="Hardware">
    <img src="https://img.shields.io/badge/license-MIT-green" alt="License">
    <br>
    <img src="https://img.shields.io/badge/Agent-Evolving-c84b31?style=flat" alt="Evolving Agent">
    <img src="https://img.shields.io/badge/Focus-Helpful%20by%20Design-f4a261?style=flat" alt="Helpful by Design">
    <img src="https://img.shields.io/badge/Mission-Better%20Workflows-2a9d8f?style=flat" alt="Better Workflows">
    <img src="https://img.shields.io/badge/Mode-Terminal%20Agent-264653?style=flat&logo=gnu-bash&logoColor=white" alt="Terminal Agent">
    <img src="https://img.shields.io/badge/Context-Workspace%20Aware-e76f51?style=flat" alt="Workspace Aware">
    <br>
    <a href="https://jameclaw.xyz/"><img src="https://img.shields.io/badge/Website-jameclaw.xyz-blue?style=flat&logo=google-chrome&logoColor=white" alt="Website"></a>
    <a href="https://jameclaw.xyz/jameclaw-docs"><img src="https://img.shields.io/badge/Docs-Official-007acc?style=flat&logo=read-the-docs&logoColor=white" alt="Docs"></a>
  </p>

**English**

</div>

---

> **JameClaw** is the agent runtime of **[Jame](https://jameclaw.xyz/jame)**, the open-source operating system for AI agents. It is a local-first AI assistant written in **Go** with a browser launcher, terminal launcher, and multi-channel gateway.

> **New to this repository?** Read [START_HERE.md](START_HERE.md) for a short guide to what each folder contains and where to begin.

This repository is tuned around the workflow that exists in the code today:

- run a local web console at `http://localhost:18800`
- manage credentials, models, channels, tools, skills, config, and logs from one UI
- keep runtime state under `~/.jameclaw`
- use the TUI launcher when working over SSH or on headless machines

If you are using JameClaw day to day, the launcher experience is the main entry point, not the older promo-heavy hardware/demo copy.

## 🧭 How JameClaw Works

JameClaw in this repo is one local agent with four practical entry points:

- **Web Console**: browser UI for chat, credentials, models, channels, tools, config, launcher settings, and logs
- **TUI Launcher**: terminal dashboard for headless servers, SSH sessions, and Raspberry Pi-style setups
- **Terminal Agent**: direct CLI chat with `jameclaw agent` for one-shot questions or interactive sessions
- **Gateway**: background bridge that connects the same agent and config to Telegram and other channels
- **Launcher skins**: built-in terminal themes with custom skin support

All of those entry points share the same local runtime state under `~/.jameclaw`.

## 🎯 What The Agent Does

- uses your configured default model to chat and act on your local workspace
- keeps one local config source for models, channels, skills, tools, and runtime behavior
- lets you manage setup visually in the Web Console, from menus in the TUI, or directly from the CLI
- can expose the same agent through chat apps once the gateway is running
- stores workspace templates, logs, auth state, and launcher settings locally

> [!CAUTION]
> **Security Notice**
>
> * **NO OFFICIAL TOKEN:** JameClaw and Jame have **not** issued any token or cryptocurrency. Any coin on `pump.fun` or other trading platforms that uses our name is a **scam**.
> * **CRYPTO WORK LIVES IN SAMSON:** Compute and on-chain work in the Jame ecosystem is done under **[Samson](https://samsonresearch.xyz/)**, a separate project.
> * **OFFICIAL DOMAINS:** The **ONLY** official websites are **[jameclaw.xyz](https://jameclaw.xyz/)** and **[samsonresearch.xyz](https://samsonresearch.xyz/)**
> * **BEWARE:** Many `.ai/.org/.com/.net/...` domains have been registered by third parties. Do not trust them.
> * **NOTE:** JameClaw is in early rapid development. There may be unresolved security issues. Do not deploy to production before v1.0.
> * **NOTE:** JameClaw has recently merged many PRs. Recent builds may use 10-20MB RAM. Resource optimization is planned after feature stabilization.

## ✨ What JameClaw Focuses On

- **Web console first**: local browser UI for chat, configuration, and day-to-day operations
- **Real terminal/TUI workflow**: multiline input, slash autocomplete, interrupt/redirect, streaming tool output, and resumable sessions for direct shell work
- **Launcher workflow**: launcher settings, auto-start support, gateway controls, and logs
- **Provider routing**: Nous, OpenRouter, OpenAI, Anthropic, Kimi/Moonshot, MiniMax, local/custom OpenAI-compatible endpoints, and model fallbacks from one config source
- **Channel management**: configure Telegram, Discord, Slack, Matrix, LINE, WeCom, Feishu, OneBot, MaixCam, and more from one place
- **Agent operations**: inspect tools, skills, raw config, and runtime status without leaving the app
- **Desktop and headless use**: browser launcher for local use and TUI launcher for SSH/server workflows

## 🗂️ Project Layout

- `web/frontend`: React/TanStack web console
- `web/backend`: Go launcher backend and embedded UI server
- `cmd/jameclaw-launcher-tui`: terminal launcher for headless environments
- `cmd/jameclaw`: CLI entry point for onboarding, chat, gateway control, and auth flows
- `pkg/`: providers, channels, tools, config, gateway, memory, and shared runtime packages

For broader product docs, use the official docs site. This README is intentionally focused on the current launcher-centric setup in this repo.

For the internal step-by-step implementation checklist, see [docs/implementation/README.md](docs/implementation/README.md).

## 📦 Install

JameClaw is a Go module at `github.com/HoratiuCode/jameclaw`. The npm package `jameclaw` is not published, and this repository has no GitHub Release binaries. Install with Go, or build from a checkout. Setup notes live at **[jameclaw.xyz/jameclaw-docs](https://jameclaw.xyz/jameclaw-docs)**.

### Install with Go

Requires Go 1.25.8 or newer. `go install` builds the default branch of [HoratiuCode/Jameclaw](https://github.com/HoratiuCode/Jameclaw).

```bash
go install github.com/HoratiuCode/jameclaw/cmd/jameclaw@latest
go install github.com/HoratiuCode/jameclaw/cmd/jameclaw-launcher-tui@latest
```

The web console package lives in `web/backend`, so `go install` names that binary `backend`. `jameclaw` looks for `jameclaw-web` on `PATH` (override with `JAMECLAW_WEB_BINARY`). Rename it after install:

```bash
go install github.com/HoratiuCode/jameclaw/web/backend@latest
mv "$(go env GOPATH)/bin/backend" "$(go env GOPATH)/bin/jameclaw-web"
```

On Windows the installed file is `backend.exe`; rename it to `jameclaw-web.exe`.

`go install` puts the binaries in `$(go env GOPATH)/bin`. On a fresh machine, or after `jameclaw uninstall`, run `jameclaw install` before `jameclaw`. `jameclaw` by itself does not start onboarding. From a checkout, `make install-startup` installs the web console under the name `jameclaw-web`.

### Build from source

```bash
git clone https://github.com/HoratiuCode/Jameclaw.git
cd Jameclaw
make deps

# Core CLI
make build

# Web console (needs pnpm for the frontend build)
make build-launcher

# Optional: terminal launcher
go build -o build/jameclaw-launcher-tui ./cmd/jameclaw-launcher-tui

# macOS desktop app. This keeps only the /Applications copy registered.
make install-macos-app

# Every supported platform, or just Raspberry Pi Zero 2 W
make build-all
make build-pi-zero

make install
```

**Raspberry Pi Zero 2 W:** Use the binary that matches your OS: 32-bit Raspberry Pi OS -> `make build-linux-arm`; 64-bit -> `make build-linux-arm64`. Or run `make build-pi-zero` to build both.

## 🚀 Quick Start Guide

### ✅ First-Time Setup

There are two different first-run paths in this repo:

- **Core CLI**: run `jameclaw install` first, then run `jameclaw`
- **Web Console / launcher**: the launcher can create the initial config automatically if it does not exist

If you want to wipe the local setup and start again from scratch:

```bash
jameclaw uninstall
jameclaw install
```

### 🌐 WebUI Launcher (Recommended for Desktop)

The WebUI Launcher is the main workflow in this repo. It provides a browser-based interface for configuration, credentials, models, channels, tools, skills, logs, and chat.

**Option 1: Double-click (Desktop)**

After downloading from [jameclaw.xyz](https://jameclaw.xyz/), double-click `jameclaw-launcher` (or `jameclaw-launcher.exe` on Windows). Your browser will open automatically at `http://localhost:18800`.

**Option 2: Command line**

```bash
jameclaw-launcher
# Open http://localhost:18800 in your browser
```

If port `18800` is already in use, stop the existing launcher or start on another port with `jameclaw-launcher -port 18801`.

> [!TIP]
> **Remote access / Docker / VM:** Add the `-public` flag to listen on all interfaces:
> ```bash
> jameclaw-launcher -public
> ```
> For phone access on the same Wi-Fi, see [Phone / Mobile Use](#-phone--mobile-use).

<p align="center">
<img src="assets/launcher-webui.png" alt="WebUI Launcher" width="600">
</p>

**Getting started:** 

Open the WebUI, then:

**1)** Add a credential  
**2)** Add or select a model  
**3)** Enable the channel you want to use  
**4)** Review launcher/config settings and start the gateway  
**5)** Use the chat and logs pages to verify everything is working

If you are using the core CLI without the launcher, the first command is `jameclaw install`, not bare `jameclaw`.

For detailed WebUI documentation, see [jameclaw.xyz/jameclaw-docs](https://jameclaw.xyz/jameclaw-docs).

<details>
<summary><b>Docker (alternative)</b></summary>

There is no published JameClaw image. `docker.io/sipeed/jameclaw` does not exist. Compose builds the gateway from `docker/Dockerfile`. Upstream PicoClaw publishes `docker.io/sipeed/picoclaw`, which is a different tree. The web console is `make build-launcher`; this repo has no launcher image build.

```bash
# 1. Clone this repo
git clone https://github.com/HoratiuCode/Jameclaw.git
cd Jameclaw

# 2. First run — auto-generates docker/data/config.json then exits
#    (only triggers when both config.json and workspace/ are missing)
docker compose -f docker/docker-compose.yml --profile gateway up --build
# The container prints "First-run setup complete." and stops.

# 3. Set your API keys
vim docker/data/config.json

# 4. Start
docker compose -f docker/docker-compose.yml --profile gateway up -d --build
```

> **Docker / VM users:** The Gateway listens on `127.0.0.1` by default. Set `JAMECLAW_GATEWAY_HOST=0.0.0.0` or use the `-public` flag to make it accessible from the host.

```bash
# Check logs
docker compose -f docker/docker-compose.yml logs -f

# Stop
docker compose -f docker/docker-compose.yml --profile gateway down

# Rebuild after pulling new commits
docker compose -f docker/docker-compose.yml --profile gateway up -d --build
```

</details>

### 💻 TUI Launcher (Recommended for Headless / SSH)

The TUI (Terminal UI) Launcher provides a full-featured terminal interface for configuration and management. Ideal for servers, Raspberry Pi, and other headless environments.

```bash
jameclaw-launcher-tui
```

<p align="center">
<img src="assets/launcher-tui.png" alt="TUI Launcher" width="600">
</p>

**Getting started:** 

Use the TUI menus to: **1)** Configure credentials and models -> **2)** Enable a channel -> **3)** Start the gateway -> **4)** Monitor logs and chat.

For detailed TUI documentation, see [jameclaw.xyz/jameclaw-docs](https://jameclaw.xyz/jameclaw-docs).

### ⌨️ Terminal Agent

If you want the fastest path without the launchers, use the core CLI agent directly:

```bash
jameclaw install
jameclaw agent
```

Or send a one-shot message:

```bash
jameclaw agent -m "Summarize this workspace and tell me where to start."
```

This mode is the best fit when you want a direct shell workflow instead of the browser UI or TUI.

The terminal agent includes the same workflow conveniences as the launcher chat: multiline input, slash-command autocomplete, interrupt/redirect while a turn is running, streaming tool output, and explicit session selection with `--session` when you want to resume or isolate work.

### 📱 Phone / Mobile Use

JameClaw can be used from a phone today in two different ways:

- **Phone as a remote Web Console**: run JameClaw on a computer/server and open the mobile web UI from your phone on the same network.
- **Android phone as the JameClaw host**: run the binary directly inside Termux on the phone.

There is not yet a released native iPhone/Android app. A standalone Android APK with built-in WebUI is planned.

#### Option 1: Phone as Web Console (available now)

Use this when JameClaw is running on your Mac, PC, server, Raspberry Pi, or another device and you want to control it from your phone.

1. Start the launcher with LAN access enabled:

```bash
jameclaw-launcher -public
```

You can also enable this from the Web Console: **Config -> Service -> Enable LAN Access**.

2. Find the computer's local IP address.

On macOS:

```bash
ipconfig getifaddr en0
```

On Linux:

```bash
hostname -I
```

On Windows:

```powershell
ipconfig
```

3. Open the Web Console from your phone browser:

```text
http://<computer-ip>:18800
```

Example:

```text
http://192.168.1.24:18800
```

4. Add it to your phone home screen if you want an app-like shortcut.

The phone UI uses the same Web Console as desktop, but with a mobile layout: the sidebar becomes a drawer, chat uses the Jame WebSocket channel, and the launcher proxies chat traffic through the same web port. If your phone sleeps or changes network, the Web Console will show offline/reconnecting state and resume the session when the browser comes back.

> [!IMPORTANT]
> LAN access exposes the launcher to other devices on your network. Use **Config -> Service -> Allowed Network CIDRs** if you want to restrict which local IP ranges can connect. Do not expose the Web Console directly to the public internet.

#### Option 2: Android host via Termux (available now)

Use this when you want the Android phone itself to run JameClaw.

1. Install [Termux](https://github.com/termux/termux-app) (download from [GitHub Releases](https://github.com/termux/termux-app/releases), or search in F-Droid / Google Play)
2. Run the following commands:

```bash
# Download the latest release
wget <releases-url>/latest/download/jameclaw_Linux_arm64.tar.gz
tar xzf jameclaw_Linux_arm64.tar.gz
pkg install proot
termux-chroot ./jameclaw install   # chroot provides a standard Linux filesystem layout
```

Then follow the Terminal Launcher section below to complete configuration. On low-memory devices, the terminal agent or TUI launcher is usually a better fit than the browser launcher.

#### Option 3: Native APK (coming soon)

A standalone Android APK with built-in WebUI is planned.

<details>
<summary><b>Terminal Launcher (for resource-constrained environments)</b></summary>

For minimal environments where only the `jameclaw` core binary is available (no Launcher UI), you can configure everything via the command line and a JSON config file.

**1. Initialize**

```bash
jameclaw install
```

This creates `~/.jameclaw/config.json` and the workspace directory.

After setup is complete, run `jameclaw` again to choose how to start, or use `jameclaw agent` directly.

**2. Configure** (`~/.jameclaw/config.json`)

```json
{
  "agents": {
    "defaults": {
      "model_name": "gpt-5.4"
    }
  },
  "model_list": [
    {
      "model_name": "gpt-5.4",
      "model": "openai/gpt-5.4",
      "api_key": "sk-your-api-key"
    }
  ]
}
```

> See `config/config.example.json` in the repo for a complete configuration template with all available options.

**3. Chat**

```bash
# One-shot question
jameclaw agent -m "What is 2+2?"

# Interactive mode
jameclaw agent

# Start gateway for chat app integration
jameclaw gateway
```

</details>

## 🔌 Models And Providers

The agent runs on whichever default model you configure in `config.json`.

In JameClaw, the practical setup paths are:

- add API-key-based models from the Web Console credentials and models pages
- pick a local model such as Ollama for offline or self-hosted use
- switch the default model from the Web Console, TUI, or `jameclaw model`
- add per-agent fallback models so a failed or rate-limited primary can roll over to another configured route

Common provider families include Nous, OpenRouter, OpenAI, Anthropic, Kimi/Moonshot, MiniMax, local Ollama, and other OpenAI-compatible backends. For the full provider matrix and advanced configuration, see [Providers & Models](docs/providers.md).

<details>
<summary><b>Local deployment (Ollama, vLLM, etc.)</b></summary>

**Ollama:**
```json
{
  "model_list": [
    {
      "model_name": "local-llama",
      "model": "ollama/llama3.1:8b",
      "api_base": "http://localhost:11434/v1"
    }
  ]
}
```

**vLLM:**
```json
{
  "model_list": [
    {
      "model_name": "local-vllm",
      "model": "vllm/your-model",
      "api_base": "http://localhost:8000/v1"
    }
  ]
}
```

For full provider configuration details, see [Providers & Models](docs/providers.md).

</details>

## 💬 Channels And Gateway

The gateway is how the same local agent is exposed to chat apps.

Typical flow:

- configure a channel in the Web Console, TUI, or config file
- start the gateway
- talk to the same agent through that channel using the same local model and workspace

JameClaw is most clearly tuned around Telegram-first setup in onboarding, but the codebase also includes broader channel support. For the full channel list and setup guides, see [Chat Apps Configuration](docs/chat-apps.md).

## 🔧 Tools

The agent can be given tools such as shell execution, web search, webhook posting, MCP servers, and skills. In this repo, the main user-facing place to inspect and manage tool availability is the Web Console tools page. Workspace-specific tool notes can also live in `workspace/TOOLS.md` for local names, hosts, devices, webhook URLs, and other environment details that should not be embedded into shared skills.

For full tool configuration details, see [Tools Configuration](docs/tools_configuration.md).

## 🎯 Skills

Skills are modular capabilities that extend your agent. They are loaded from `SKILL.md` files in your workspace and can be managed from the Web Console or the CLI.

**Install skills from ClawHub:**

```bash
jameclaw skills search "web scraping"
jameclaw skills install <skill-name>
```

**Configure ClawHub token** (optional, for higher rate limits):

Add to your `config.json`:
```json
{
  "tools": {
    "skills": {
      "registries": {
        "clawhub": {
          "auth_token": "your-clawhub-token"
        }
      }
    }
  }
}
```

For more details, see [Tools Configuration - Skills](docs/tools_configuration.md#skills-tool).

## 🔗 MCP (Model Context Protocol)

JameClaw supports [MCP](https://modelcontextprotocol.io/) so the agent can use external tools and data sources beyond the built-in runtime.

```json
{
  "tools": {
    "mcp": {
      "enabled": true,
      "servers": {
        "filesystem": {
          "enabled": true,
          "command": "npx",
          "args": ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
        }
      }
    }
  }
}
```

For full MCP configuration (stdio, SSE, HTTP transports, Tool Discovery), see [Tools Configuration - MCP](docs/tools_configuration.md#mcp-tool).

## 🖥️ CLI Reference

| Command                   | Description                      |
| ------------------------- | -------------------------------- |
| `jameclaw`                | Start the default chooser after setup |
| `jameclaw install`        | Initialize config & workspace    |
| `jameclaw onboard`        | Legacy alias for install         |
| `jameclaw uninstall`      | Remove local state and reset setup |
| `jameclaw agent -m "..."` | Chat with the agent              |
| `jameclaw agent`          | Interactive chat mode            |
| `jameclaw gateway`        | Start the gateway                |
| `jameclaw status`         | Show status                      |
| `jameclaw version`        | Show version info                |
| `jameclaw model`          | View or switch the default model |
| `jameclaw cron list`      | List all scheduled jobs          |
| `jameclaw cron add ...`   | Add a scheduled job              |
| `jameclaw cron disable`   | Disable a scheduled job          |
| `jameclaw cron remove`    | Remove a scheduled job           |
| `jameclaw skills list`    | List installed skills            |
| `jameclaw skills install` | Install a skill                  |
| `jameclaw migrate`        | Migrate data from older versions |
| `jameclaw auth login`     | Authenticate with providers      |

### ⏰ Scheduled Tasks / Reminders

JameClaw supports scheduled reminders and recurring tasks through the `cron` tool:

* **One-time reminders**: "Remind me in 10 minutes" -> triggers once after 10min
* **Recurring tasks**: "Remind me every 2 hours" -> triggers every 2 hours
* **Cron expressions**: "Remind me at 9am daily" -> uses cron expression

## 📚 Documentation

For detailed guides beyond this README:

| Topic | Description |
|-------|-------------|
| [Docker & Quick Start](docs/docker.md) | Docker Compose setup, Launcher/Agent modes |
| [Chat Apps](docs/chat-apps.md) | Channel setup guides and gateway behavior |
| [Configuration](docs/configuration.md) | Environment variables, workspace layout, security sandbox |
| [Providers & Models](docs/providers.md) | Provider setup, model routing, and `model_list` configuration |
| [Spawn & Async Tasks](docs/spawn-tasks.md) | Quick tasks, long tasks with spawn, async sub-agent orchestration |
| [Hooks](docs/hooks/README.md) | Event-driven hook system: observers, interceptors, approval hooks |
| [Steering](docs/steering.md) | Inject messages into a running agent loop between tool calls |
| [SubTurn](docs/subturn.md) | Subagent coordination, concurrency control, lifecycle |
| [Troubleshooting](docs/troubleshooting.md) | Common issues and solutions |
| [Tools Configuration](docs/tools_configuration.md) | Per-tool enable/disable, exec policies, MCP, Skills |
| [Hardware Compatibility](docs/hardware-compatibility.md) | Tested boards, minimum requirements |

Built with Claude
