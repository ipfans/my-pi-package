# my-pi-package

Opinionated installer for a full-featured [Pi](https://github.com/earendil-works/pi-mono) coding agent setup. Plugins are declared in the root **`catalog.yaml`** (pinned versions or `latest`).

## Install

Download a release binary from [GitHub Releases](https://github.com/ipfans/my-pi-package/releases), or:

```bash
go install github.com/ipfans/my-pi-package/cmd/my-pi-package@latest
```

## Quick start

```bash
my-pi-package              # interactive picker (TTY)
my-pi-package --yes        # install full catalog
my-pi-package status
my-pi-package doctor
```

## Commands

| Command | Description |
| --- | --- |
| `my-pi-package` / `install` | Install catalog packages |
| `status` | Show installed / missing packages |
| `update` | Refresh Compound (if present) + `pi update` |
| `remove <id>` | Remove a package |
| `doctor` | Environment health check |
| `skills install <source>` | Install agent skills from a marketplace repo |
| `skills remove` | Remove installed agent skills |

### Install options

```
--only core,ui          # categories or package ids
--except themes
-l, --local             # project .pi/settings.json
-y, --yes               # non-interactive
--catalog path.yaml     # custom catalog
```

### Skills (marketplace)

`skills install` and `skills remove` use `~/.agents/skills` by default so compatible harnesses can share skills. Use `-l` or `--local` for the current project's `./.agents/skills`. These paths are independent of `PI_CODING_AGENT_DIR`.

Skill discovery follows marketplace and `plugin.json` rules for the default `skills/` directory, explicit `skills` paths, and a root `SKILL.md`.

```bash
my-pi-package skills install ipfans/demo-plugin   # clone GitHub, TUI pick plugins
my-pi-package skills install ipfans/demo-plugin -y --all
my-pi-package skills remove                       # TUI pick skills to delete
my-pi-package skills remove -y --only ce-plan
```

## Plugin catalog

Use a catalog ID or category with `--only` and `--except`. The install sources and versions are defined in [`catalog.yaml`](./catalog.yaml).

### Core

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `subagents` | [`pi-subagents`](https://www.npmjs.com/package/pi-subagents) | Sub-agent execution |
| `pi-ask-user` | [`pi-ask-user`](https://www.npmjs.com/package/pi-ask-user) | Ask-user prompts |
| `mcp` | [`pi-mcp-adapter`](https://www.npmjs.com/package/pi-mcp-adapter) | MCP server integration |
| `web-access` | [`pi-web-access`](https://www.npmjs.com/package/pi-web-access) | Web search and page fetch |
| `memory` | [`pi-memory`](https://www.npmjs.com/package/pi-memory) | Persistent Markdown memory |
| `plan` | [`@devkade/pi-plan`](https://www.npmjs.com/package/@devkade/pi-plan) | /plan command |
| `simplify` | [`pi-simplify`](https://www.npmjs.com/package/pi-simplify) | Code simplify review |
| `add-dir` | [`pi-add-dir`](https://www.npmjs.com/package/pi-add-dir) | Add external directories |
| `prompt-templates` | [`pi-prompt-template-model`](https://www.npmjs.com/package/pi-prompt-template-model) | Prompt template model switching |
| `claude-cli` | [`pi-claude-cli`](https://www.npmjs.com/package/pi-claude-cli) | Claude Code CLI provider |
| `cache-optimizer` | [`pi-cache-optimizer`](https://www.npmjs.com/package/pi-cache-optimizer) | Cache optimizer |
| `pi-otel` | [`pi-otel`](https://www.npmjs.com/package/pi-otel) | OpenTelemetry tracing |
| `structured-output` | [`@ipfans/pi-structured-output`](https://www.npmjs.com/package/@ipfans/pi-structured-output) | JSON Schema-validated structured output |
| `goal` | [`pi-goal-x`](https://www.npmjs.com/package/pi-goal-x) | Goal tracking |
| `advisor-flow` | [`pi-advisor-flow`](https://www.npmjs.com/package/pi-advisor-flow) | Advisor and executor workflow |
| `chrome` | [`pi-chrome`](https://www.npmjs.com/package/pi-chrome) | Signed-in Chrome control |
| `computer-use` | [`@injaneity/pi-computer-use`](https://www.npmjs.com/package/@injaneity/pi-computer-use) | Desktop computer use |

### UI

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `extension-settings` | [`@juanibiapina/pi-extension-settings`](https://www.npmjs.com/package/@juanibiapina/pi-extension-settings) | Settings support for powerbar |
| `plannotator` | [`@plannotator/pi-extension`](https://www.npmjs.com/package/@plannotator/pi-extension) | Planning and annotation workflow |
| `slopchop` | [`pi-slopchop`](https://www.npmjs.com/package/pi-slopchop) | Diff review and annotation |
| `powerbar` | [`@juanibiapina/pi-powerbar`](https://www.npmjs.com/package/@juanibiapina/pi-powerbar) | Powerbar UI |
| `usage` | [`@tmustier/pi-usage-extension`](https://www.npmjs.com/package/@tmustier/pi-usage-extension) | Usage and cost dashboard |
| `pi-context-usage` | [`pi-context-usage`](https://www.npmjs.com/package/pi-context-usage) | Context window usage visualization |
| `pi-context-view` | [`pi-context-view`](https://www.npmjs.com/package/pi-context-view) | Context usage and injection inspector |
| `raw-paste` | [`@tmustier/pi-raw-paste`](https://www.npmjs.com/package/@tmustier/pi-raw-paste) | Raw paste command |
| `todos` | [`@tintinweb/pi-tasks`](https://www.npmjs.com/package/@tintinweb/pi-tasks) | Todo list management |
| `btw` | [`pi-btw`](https://www.npmjs.com/package/pi-btw) | Side-chat popover |
| `interactive-shell` | [`pi-interactive-shell`](https://www.npmjs.com/package/pi-interactive-shell) | Interactive shell overlays |
| `statusline` | [`@narumitw/pi-statusline`](https://www.npmjs.com/package/@narumitw/pi-statusline) | Information-rich statusline footer |
| `pretty` | [`@heyhuynhgiabuu/pi-pretty`](https://www.npmjs.com/package/@heyhuynhgiabuu/pi-pretty) | Enhanced terminal tool output |

### Research

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `autoresearch` | [`pi-autoresearch`](https://www.npmjs.com/package/pi-autoresearch) | Autonomous experiment loop |
| `ralph-wiggum` | [`@tmustier/pi-ralph-wiggum`](https://www.npmjs.com/package/@tmustier/pi-ralph-wiggum) | Ralph Wiggum agent loop |

### Frameworks

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `ponytail` | [`@dietrichgebert/ponytail`](https://www.npmjs.com/package/@dietrichgebert/ponytail) | Lazy senior dev mode |

### Themes

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `curated-themes` | [`@victor-software-house/pi-curated-themes`](https://www.npmjs.com/package/@victor-software-house/pi-curated-themes) | 65 curated dark themes |
| `terminal-theme` | [`pi-terminal-theme`](https://www.npmjs.com/package/pi-terminal-theme) | Terminal ANSI theme |

### Providers

| Catalog ID | npm package | Purpose |
| --- | --- | --- |
| `pi-cursor-sdk` | [`pi-cursor-sdk`](https://www.npmjs.com/package/pi-cursor-sdk) | Cursor SDK provider |
| `antigravity-bridge` | [`@estebanforge/pi-antigravity-bridge`](https://www.npmjs.com/package/@estebanforge/pi-antigravity-bridge) | Antigravity Gemini provider |
| `xai-oauth` | [`pi-xai-oauth`](https://www.npmjs.com/package/pi-xai-oauth) | xAI OAuth provider |
| `cliproxyapi-provider` | [`@router-for-me/pi-cliproxyapi-provider`](https://www.npmjs.com/package/@router-for-me/pi-cliproxyapi-provider) | CLI Proxy API provider |

## Development

Requires [Task](https://taskfile.dev) (optional) and Go 1.22+.

```bash
task build              # → bin/my-pi-package
task test
task run -- status
task check              # fmt + vet + test
```

Without Task:

```bash
go test ./...
go build -o bin/my-pi-package ./cmd/my-pi-package
```

## Release

Push a version tag; GitHub Actions runs [GoReleaser](https://goreleaser.com):

```bash
git tag v0.1.0
git push origin v0.1.0
```

Local snapshot:

```bash
task release:snapshot   # requires goreleaser
```

## Docs

Design notes live in [`docs/`](./docs/).
