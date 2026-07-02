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

> Fork branch: [`feat/opencode-prompt-cache`](https://github.com/teededung/Kiro-Go/tree/feat/opencode-prompt-cache) on [teededung/Kiro-Go](https://github.com/teededung/Kiro-Go). These features are not in upstream Quorinex/Kiro-Go yet. All fork-specific docs below are in English.

```bash
git clone -b feat/opencode-prompt-cache https://github.com/teededung/Kiro-Go.git
cd Kiro-Go
docker compose up -d --build
```

### OpenCode configuration

Add the provider below to `~/.config/opencode/opencode.json` under `"provider"`. Create an API key in the Kiro-Go admin panel (**Settings → API Keys**) and replace the placeholder `apiKey`. `setCacheKey: true` is recommended; this fork also auto-injects cache breakpoints when the client sends none.

```json
{
  "provider": {
    "kiro-go": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {
        "baseURL": "http://localhost:8080/v1",
        "apiKey": "sk-your-kiro-go-api-key",
        "timeout": false,
        "chunkTimeout": 300000,
        "setCacheKey": true
      },
      "models": {
        "claude-opus-4.8-thinking": {
          "name": "Claude Opus 4.8 Thinking",
          "reasoning": true,
          "limit": {
            "context": 1000000,
            "output": 64000
          },
          "modalities": {
            "input": ["text", "image", "pdf"],
            "output": ["text"]
          },
          "variants": {
            "low": { "thinkingConfig": { "thinkingBudget": 8192 } },
            "medium": { "thinkingConfig": { "thinkingBudget": 16384 } },
            "max": { "thinkingConfig": { "thinkingBudget": 32768 } }
          }
        },
        "claude-opus-4-7-thinking": {
          "name": "Claude Opus 4.7 Thinking",
          "reasoning": true,
          "limit": { "context": 1000000, "output": 64000 },
          "modalities": {
            "input": ["text", "image", "pdf"],
            "output": ["text"]
          },
          "variants": {
            "low": { "thinkingConfig": { "thinkingBudget": 8192 } },
            "medium": { "thinkingConfig": { "thinkingBudget": 16384 } },
            "high": { "thinkingConfig": { "thinkingBudget": 24576 } },
            "max": { "thinkingConfig": { "thinkingBudget": 32768 } }
          }
        },
        "claude-sonnet-5-thinking": {
          "name": "Claude Sonnet 5 Thinking",
          "reasoning": true,
          "limit": {
            "context": 1000000,
            "output": 64000
          },
          "modalities": {
            "input": ["text", "image", "pdf"],
            "output": ["text"]
          },
          "variants": {
            "low": { "thinkingConfig": { "thinkingBudget": 8192 } },
            "medium": { "thinkingConfig": { "thinkingBudget": 16384 } },
            "max": { "thinkingConfig": { "thinkingBudget": 32768 } }
          }
        }
      }
    }
  }
}
```

Select a model in OpenCode, for example `kiro-go/claude-sonnet-5-thinking`. For direct Kiro auth without this proxy, see [opencode-kiro-auth](https://github.com/tickernelz/opencode-kiro-auth).

### Native thinking effort (Sonnet 5 / Opus 4.8+)

- Maps OpenCode `thinkingConfig.thinkingBudget` and explicit effort hints to Kiro native `output_config.effort` (`low` through `max`, including `xhigh` on supported models).
- Sends `additionalModelRequestFields` on effort-capable models instead of legacy `<thinking_mode>` XML when possible.
- Falls back to legacy XML only for models without native effort support.
- Admin request logs expose `thinkingMode` (`native_effort`, `legacy_xml`, or `off`) and the resolved effort level.

### Prompt cache

- **Client forwarding** — Translates Anthropic `cache_control` and OpenAI-compatible `cache_control` on system blocks, messages, assistant history, the current turn, and tools into Kiro `cachePoint` breakpoints.
- **Auto-inject** — When the client sends no breakpoints (typical for OpenCode over the OpenAI API even with `setCacheKey: true`), the proxy injects breakpoints on system priming, trailing tools, and the last history message.
- **Usage reporting** — A local prompt-cache tracker surfaces `cache_creation_input_tokens` and `cache_read_input_tokens` on both Claude and OpenAI response paths when breakpoints are active.
- **Admin** — Request logs show `cachePointTotal / clientCacheBreakpoints`. Example: `3/0` means three proxy-injected breakpoints and zero from the client.

### Usage and context telemetry

- Resolves input tokens from the Kiro event stream with kirocc-aligned priority: stream metadata or metering, then client estimate, then `contextUsagePercentage`.
- When the client estimate is inflated (common after OpenCode compaction), prefers Kiro `context_usage` if the estimate exceeds three times the upstream value.
- The admin context column displays **Kiro context tokens** instead of inflated client estimates, so context % reflects upstream reality.
- Logs `usageSource` (`estimated`, `context_usage`, `metadata`, and others), `upstreamBytes`, payload size, and per-request Kiro context percentage.

### OpenCode session and compaction awareness

- Captures `X-Session-Id`, `x-session-affinity`, and parent session headers in admin logs to correlate multi-turn agent runs.
- Marks **compaction requests** when the last user message contains OpenCode's anchored-summary prompt (`Create a new anchored summary`).
- Marks **post-compaction** turns when history length collapses sharply within the same session.
- Raises **context drop** warnings when input tokens or context % fall sharply versus the previous request in the same session, with false-positive suppression when the prior row used an inflated client estimate and the current row reports Kiro `context_usage`.

### Admin log viewer upgrades

- Expanded per-request context cell: tokens, percentage, usage source, estimate versus billed versus Kiro counts, history length, cache ratio, and compaction or truncation flags.
- Payload inspector with separate **Client** and **Upstream (Kiro)** JSON tabs.
- Structured upstream summary in logs: model, thinking mode, tool count, cache-point breakdown, and truncation stats.

### Token estimation

- Uses a post-translation Kiro payload estimate (`estimateKiroPayloadInputTokens`) when it is more accurate than the raw client estimate after proxy transforms.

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
