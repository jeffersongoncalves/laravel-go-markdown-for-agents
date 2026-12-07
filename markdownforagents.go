// Package markdownforagents serves Markdown to AI agents in Laravel for Go: a web middleware
// that converts text/html responses to text/markdown when the client's Accept prefers it,
// keeping only the main content, with YAML front matter (title, url) and an optional
// Content-Signal header.
package markdownforagents

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	laravel "go.laravel.com"
	"go.laravel.com/web"
	"golang.org/x/net/html"
)

// Config holds the package settings.
type Config struct {
	Enabled bool // MARKDOWN_FOR_AGENTS_ENABLED, default true
	// Element holds the page content, default "main" (falls back to body).
	Element string
	// RemoveNodes are dropped before conversion.
	RemoveNodes []string
	// FrontMatter prepends ---\ntitle: ..\nurl: ..\n---. Default true.
	FrontMatter bool
	// ContentSignal is the Content-Signal header value (ai-train=no, search=yes);
	// MARKDOWN_FOR_AGENTS_CONTENT_SIGNAL.
	ContentSignal string
	// Except lists paths never converted; a trailing * matches a prefix.
	Except []string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{
		Enabled:     true,
		Element:     "main",
		RemoveNodes: []string{"script", "style", "noscript", "svg", "template", "form", "button", "iframe", "nav", "footer"},
		FrontMatter: true,
	}
}

// Package is the registered converter.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Package{configure: configure, config: cfg}
}

// WithConfig returns a converter with cfg as is.
func WithConfig(cfg Config) *Package { return &Package{config: cfg} }

// Register reads MARKDOWN_FOR_AGENTS_* and appends Negotiate to the web stack.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Enabled = env.Bool("MARKDOWN_FOR_AGENTS_ENABLED", cfg.Enabled)
	cfg.ContentSignal = env.String("MARKDOWN_FOR_AGENTS_CONTENT_SIGNAL", "")
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Middleware(func(m *laravel.Middleware) { m.Web.Append(Negotiate{Package: p}) })
	return nil
}

// From resolves the registered converter.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Negotiate converts GET HTML responses to Markdown for clients preferring text/markdown,
// and adds Vary: Accept to every HTML response it inspects.
type Negotiate struct{ Package *Package }

// Handle implements web.Middleware.
func (m Negotiate) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := m.Package.config
	res := next(r)
	if !cfg.Enabled || r.Method != http.MethodGet || m.Package.excluded(r.URL.Path) ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		return res
	}
	res.Header.Add("Vary", "Accept")
	status := res.Status
	if status == 0 {
		status = http.StatusOK
	}
	if status != http.StatusOK || res.Body == nil || r.Prefers("text/html", "text/markdown") != "text/markdown" {
		return res
	}
	markdown, err := m.Package.Convert(string(res.Body), r.FullURL())
	if err != nil {
		return res
	}
	res.Body = []byte(markdown)
	res.Header.Set("Content-Type", "text/markdown; charset=utf-8")
	res.Header.Del("Content-Length")
	res.Header.Del("ETag")
	if cfg.ContentSignal != "" {
		res.Header.Set("Content-Signal", cfg.ContentSignal)
	}
	return res
}

func (p *Package) excluded(path string) bool {
	path = strings.TrimLeft(path, "/")
	return slices.ContainsFunc(p.config.Except, func(pattern string) bool {
		pattern = strings.TrimLeft(pattern, "/")
		if prefix, ok := strings.CutSuffix(pattern, "*"); ok {
			return strings.HasPrefix(path, prefix)
		}
		return pattern == path
	})
}

// Convert turns a page's main content into Markdown, with front matter when enabled (url
// is left out when empty).
func (p *Package) Convert(page, url string) (string, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return "", err
	}
	title := ""
	if t := find(doc, "title"); t != nil {
		title = strings.TrimSpace(text(t))
	}
	content := find(doc, p.config.Element)
	if content == nil {
		content = find(doc, "body")
	}
	if content == nil {
		content = doc
	}
	remove(content, p.config.RemoveNodes)
	out, err := htmltomarkdown.ConvertNode(content)
	if err != nil {
		return "", err
	}
	markdown := tidy(string(out))
	if !p.config.FrontMatter {
		return markdown, nil
	}
	// A JSON string is a valid YAML scalar, so titles with ":" stay safe.
	quoted, _ := json.Marshal(title)
	front := "---\ntitle: " + string(quoted) + "\n"
	if url != "" {
		front += "url: " + url + "\n"
	}
	return front + "---\n\n" + markdown, nil
}

func find(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := find(c, tag); found != nil {
			return found
		}
	}
	return nil
}

func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(text(c))
	}
	return b.String()
}

func remove(n *html.Node, tags []string) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.ElementNode && slices.Contains(tags, c.Data) {
			n.RemoveChild(c)
		} else {
			remove(c, tags)
		}
		c = next
	}
}

// tidy trims line ends, collapses 3+ newlines to a blank line and ends with one newline.
func tidy(markdown string) string {
	var lines []string
	blank := false
	for line := range strings.Lines(markdown) {
		line = strings.TrimRight(line, " \t\r\n")
		if line == "" && blank {
			continue
		}
		blank = line == ""
		lines = append(lines, line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n")) + "\n"
}
