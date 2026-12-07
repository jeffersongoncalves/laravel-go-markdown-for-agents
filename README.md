![Laravel Go Markdown for Agents](banners/laravel-go-markdown-for-agents.png)

# Laravel Go Markdown for Agents

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-markdown-for-agents?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-markdown-for-agents/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-markdown-for-agents/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-markdown-for-agents/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-markdown-for-agents?style=flat-square)](LICENSE.md)

Serve Markdown to AI agents in [Laravel for Go](https://go.laravel.com). A web middleware converts `text/html` responses to `text/markdown` when the client's `Accept` prefers it:

- only the main content (`<main>`, else `<body>`), without scripts, navigation, footers or forms;
- YAML front matter with the page title and URL;
- an optional `Content-Signal` header (`ai-train=no, search=yes`);
- `Vary: Accept` on every HTML response it inspects, so caches keep both versions.

Go port of [jeffersongoncalves/laravel-markdown-for-agents](https://github.com/jeffersongoncalves/laravel-markdown-for-agents), with [html-to-markdown](https://github.com/JohannesKaufmann/html-to-markdown) for the conversion.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-markdown-for-agents
```

```go
import markdownforagents "github.com/jeffersongoncalves/laravel-go-markdown-for-agents"

laravel.Options{
	Packages: []laravel.Package{markdownforagents.New()},
}
```

Registering appends `Negotiate` to the web stack.

```bash
curl -H "Accept: text/markdown" https://example.com/docs
```

```markdown
---
title: "Docs: Intro"
url: https://example.com/docs
---

# Intro

Hello **agents**.
```

## Configuration

| Setting | Env | Default |
|---|---|---|
| `Enabled` | `MARKDOWN_FOR_AGENTS_ENABLED` | `true` |
| `ContentSignal` | `MARKDOWN_FOR_AGENTS_CONTENT_SIGNAL` | — (no header) |
| `Element` | — | `main` (falls back to `body`) |
| `RemoveNodes` | — | `script`, `style`, `noscript`, `svg`, `template`, `form`, `button`, `iframe`, `nav`, `footer` |
| `FrontMatter` | — | `true` |
| `Except` | — | none; a trailing `*` matches a prefix |

```go
markdownforagents.New(func(cfg *markdownforagents.Config) {
	cfg.Element = "article"
	cfg.Except = []string{"admin/*"}
})
```

Only `GET` requests answered `200` with a buffered HTML body are converted. Downloads and streams pass through.

Outside the middleware: `markdownforagents.From(r).Convert(html, url)`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
