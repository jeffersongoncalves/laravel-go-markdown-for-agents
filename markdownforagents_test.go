package markdownforagents_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	mfa "github.com/jeffersongoncalves/laravel-go-markdown-for-agents"
)

const page = `<!doctype html><html><head><title>Docs: Intro</title></head><body>
<nav>menu</nav><main><h1>Intro</h1><p>Hello <b>agents</b>.</p><script>x()</script>


<p>Bye</p></main><footer>foot</footer></body></html>`

func TestConvertsMainWithFrontMatter(t *testing.T) {
	md, err := mfa.New().Convert(page, "https://x.test/docs")
	want := "---\ntitle: \"Docs: Intro\"\nurl: https://x.test/docs\n---\n\n# Intro\n\nHello **agents**.\n\nBye\n"
	if err != nil || md != want {
		t.Errorf("Convert = %q, %v", md, err)
	}
	plain, _ := mfa.New(func(cfg *mfa.Config) { cfg.FrontMatter = false }).Convert(page, "")
	if !strings.HasPrefix(plain, "# Intro") {
		t.Errorf("plain = %q", plain)
	}
}

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{mfa.New(func(cfg *mfa.Config) { cfg.Except = []string{"raw/*"} })},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/docs", func(*web.Request) *web.Response { return web.HTML(page) })
			route.Get("/raw/page", func(*web.Request) *web.Response { return web.HTML(page) })
		}},
	}, laraveltest.Env(map[string]string{"MARKDOWN_FOR_AGENTS_CONTENT_SIGNAL": "ai-train=no"}))
}

func TestNegotiatesOnAccept(t *testing.T) {
	client := newApp(t)
	md := client.WithHeader("Accept", "text/markdown").Get("/docs").AssertOK().
		AssertHeader("Content-Type", "text/markdown; charset=utf-8").
		AssertHeader("Content-Signal", "ai-train=no").
		AssertHeader("Vary", "Accept")
	if !strings.Contains(md.Body, "# Intro") || strings.Contains(md.Body, "menu") {
		t.Errorf("markdown = %q", md.Body)
	}

	html := newApp(t).WithHeader("Accept", "text/html").Get("/docs").AssertOK().AssertHeader("Vary", "Accept")
	if !strings.Contains(html.Body, "<main>") {
		t.Errorf("html = %q", html.Body)
	}

	raw := newApp(t).WithHeader("Accept", "text/markdown").Get("/raw/page").AssertOK()
	if !strings.Contains(raw.Body, "<main>") {
		t.Errorf("excluded path converted: %q", raw.Body)
	}
}
