# Kiro-Go

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Convert Kiro accounts to OpenAI / Anthropic compatible API service.

[English](README.md) | [中文](README_CN.md)

If this project helps you, a Star would mean a lot.

## Features

- Anthropic `/v1/messages` & OpenAI `/v1/chat/completions`
- Multi-account pool with round-robin load balancing
- Auto token refresh, SSE streaming, Web admin panel
- Multiple auth: AWS Builder ID, IAM Identity Center (Enterprise SSO), SSO Token, local cache, credentials JSON
- Usage tracking, account import/export, i18n (CN / EN)
- Support configuring outbound proxy (SOCKS5 / HTTP)

## Quick Start

### Docker Compose (Recommended)

```bash
git clone https://github.com/Quorinex/Kiro-Go.git
cd Kiro-Go
mkdir -p data
docker-compose up -d
```

### Docker Run

```bash
docker run -d \
  --name kiro-go \
  -p 8080:8080 \
  -e ADMIN_PASSWORD=your_secure_password \
  -v /path/to/data:/app/data \
  --restart unless-stopped \
  ghcr.io/quorinex/kiro-go:latest
```

### Build from Source

```bash
git clone https://github.com/Quorinex/Kiro-Go.git
cd Kiro-Go
go build -o kiro-go .
./kiro-go
```

### Deploy on Zeabur

The repo already includes a `Dockerfile`, so it builds and runs on Zeabur out of the box.

**Option 1: Dashboard (one-click)**

1. Fork this repo to your GitHub account.
2. In Zeabur, create a new service and choose **Deploy from GitHub**, then select your fork.
3. Zeabur auto-detects the `Dockerfile` and builds the image.
4. In the **Networking** tab, expose port `8080` and bind a domain.
5. In the **Variables** tab, set at least `ADMIN_PASSWORD` (admin panel password).
6. Mount a Volume at `/app/data` if you want accounts / config to survive redeploys.

**Option 2: CLI**

```bash
npm i -g zeabur
zeabur auth login
zeabur deploy
```

> Run the commands from the project root. The CLI writes `.zeabur/context.json` to remember the target project / service — it contains personal IDs, so don't commit it.

Once the service is up, open `https://<your-domain>/admin` to log in.

Config is auto-created at `data/config.json`. Mount `/app/data` for persistence. The default admin password is `changeme` — override it via the `ADMIN_PASSWORD` env var or change it in the admin panel before going to production.

## Usage

Open `http://localhost:8080/admin`, log in, add accounts, then call the API:

```bash
# Claude
curl http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "anthropic-version: 2023-06-01" \
  -d '{"model":"claude-sonnet-4.5","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'

# OpenAI
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer any" \
  -d '{"model":"gpt-4o","messages":[{"role":"user","content":"Hello!"}]}'
```

## Thinking Mode

Append a suffix (default `-thinking`) to the model name, e.g. `claude-sonnet-4.5-thinking`. Claude-compatible requests that include a top-level `thinking` config such as `{"type":"enabled","budget_tokens":2048}` or `{"type":"adaptive"}` also enable thinking mode automatically. Configure output format in the admin panel under Settings - Thinking Mode.

## OpenCode & Proxy Enhancements

This fork (`feat/opencode-prompt-cache`) adds integration and observability aimed at [OpenCode](https://opencode.ai) and long-running agent sessions. Upstream Quorinex/Kiro-Go does not include these yet.

### Native thinking effort (Sonnet 5 / Opus 4.8+)

- Maps OpenCode `thinkingConfig.thinkingBudget` and explicit effort hints to Kiro's native `output_config.effort` (`low` → `max`, including `xhigh` on supported models).
- Uses `additionalModelRequestFields` on effort-capable models instead of legacy `<thinking_mode>` XML when possible.
- Falls back to legacy XML only for models that do not support native effort.
- Admin logs show `thinkingMode: native_effort | legacy_xml | off` and the resolved effort level.

### Prompt cache

- **Client forwarding**: Anthropic `cache_control` and OpenAI-compatible `cache_control` on system, messages, assistant history, current turn, and tools are translated to Kiro `cachePoint` breakpoints.
- **Auto-inject**: When the client sends no breakpoints (common with OpenCode `setCacheKey` over the OpenAI API), the proxy injects breakpoints on system priming, trailing tools, and the last history message.
- **Usage reporting**: Local prompt-cache tracker reports `cache_creation_input_tokens` / `cache_read_input_tokens` on both Claude and OpenAI response paths when breakpoints are active.
- **Admin**: Request logs show `cachePointTotal / clientCacheBreakpoints` (e.g. `3/0` = proxy-injected cache, client sent none).

### Usage & context telemetry

- Resolves input tokens from the Kiro stream with kirocc-aligned priority: stream metadata/metering → client estimate → `contextUsagePercentage`.
- When OpenCode's client estimate is inflated (e.g. after compaction), trusts Kiro `context_usage` if estimate exceeds 3× the upstream value.
- Admin context column prefers **Kiro context tokens** over client estimates so context % stays stable (~19% real vs ~70% estimated).
- Tracks `usageSource` (`estimated`, `context_usage`, `metadata`, …), `upstreamBytes`, payload size, and per-request Kiro context %.

### OpenCode session & compaction awareness

- Reads `X-Session-Id` / `x-session-affinity` (and parent session headers) into admin logs for correlating multi-turn agent runs.
- Detects OpenCode **compaction requests** (`Create a new anchored summary` in the last user message).
- Flags **post-compaction** turns when history collapses sharply within the same session.
- Warns on suspected **upstream context drops** (large input or context % decrease vs. the previous request in the same session), with false-positive suppression when switching from inflated estimates to Kiro-reported context.

### Admin log viewer upgrades

- Richer per-request context cell: tokens, %, usage source, estimate vs. billed vs. Kiro, history length, cache ratio, compaction/truncation flags.
- Payload inspector with **Client** vs **Upstream (Kiro)** JSON tabs.
- Structured upstream summary: model, thinking mode, tool count, cache-point breakdown, truncation stats.

### Token estimation

- Post-translation Kiro payload token estimate (`estimateKiroPayloadInputTokens`) used when it is more accurate than the raw client estimate after proxy transforms/truncation guards.

## Outbound Proxy

For users in restricted network regions, configure an outbound proxy in the admin panel under **Settings - Outbound Proxy Settings**. Supports SOCKS5 and HTTP proxies.

The setting takes effect immediately without restarting.

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CONFIG_PATH` | Config file path | `data/config.json` |
| `ADMIN_PASSWORD` | Admin panel password (overrides config) | - |

## Contributing

Friendly discussion is welcome. If you run into issues, try asking Claude Code, Codex, or similar tools for help first — most problems can be solved that way. PRs are even better.

## Friend Links

- [LINUX DO](https://linux.do)

## Disclaimer

For educational and research purposes only. Not affiliated with Amazon, AWS, or Kiro. Users are responsible for complying with applicable terms of service and laws. Use at your own risk.

## License

[MIT](LICENSE)
