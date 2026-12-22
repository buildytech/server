package laravelgo

const themeCSS = `:root {
  --bg: #ffffff;
  --surface: #f8fafc;
  --surface-elevated: #ffffff;
  --border: #e2e8f0;
  --text: #0f172a;
  --muted: #475569;
  --accent: #0f172a;
  --accent-contrast: #ffffff;
  --accent-hover: #1e293b;
  --danger: #b91c1c;
  --success: #15803d;
  --radius-sm: 0.5rem;
  --radius-md: 0.75rem;
  --radius-lg: 1rem;
  --shadow-sm: 0 1px 2px rgba(15, 23, 42, 0.06);
  --shadow-md: 0 8px 24px rgba(15, 23, 42, 0.08);
  --font-sans: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
}
`

const appCSS = `*, *::before, *::after {
  box-sizing: border-box;
}

html, body {
  margin: 0;
  padding: 0;
  background: var(--bg);
  color: var(--text);
  font-family: var(--font-sans);
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}

a {
  color: inherit;
  text-decoration: none;
}

.container {
  width: 100%;
  max-width: 1080px;
  margin: 0 auto;
  padding: 0 1.5rem;
}

.site-header {
  position: sticky;
  top: 0;
  z-index: 20;
  background: rgba(255, 255, 255, 0.92);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid var(--border);
}

.site-header .container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 4.25rem;
  gap: 1.5rem;
}

.brand {
  font-weight: 700;
  font-size: 1.05rem;
  letter-spacing: -0.02em;
  color: var(--text);
}

.site-nav {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
}

.site-nav a {
  display: inline-flex;
  align-items: center;
  padding: 0.45rem 0.85rem;
  border-radius: var(--radius-sm);
  font-size: 0.92rem;
  font-weight: 500;
  color: var(--muted);
  transition: background-color 140ms ease, color 140ms ease;
}

.site-nav a:hover,
.site-nav a[aria-current="page"] {
  background: var(--surface);
  color: var(--text);
}

.site-main {
  padding: 3rem 0 4.5rem;
}

.hero {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  padding: 3rem 2.25rem;
  margin-bottom: 2.5rem;
}

.badge {
  display: inline-block;
  padding: 0.25rem 0.7rem;
  border-radius: 9999px;
  background: var(--surface-elevated);
  border: 1px solid var(--border);
  font-size: 0.78rem;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--muted);
  margin-bottom: 1rem;
}

.hero h1 {
  margin: 0 0 0.85rem;
  font-size: clamp(1.85rem, 3.6vw, 2.75rem);
  line-height: 1.15;
  letter-spacing: -0.03em;
}

.hero p {
  margin: 0 0 1.5rem;
  max-width: 60ch;
  color: var(--muted);
  font-size: 1.05rem;
}

.cta {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.7rem 1.3rem;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: var(--accent-contrast);
  font-size: 0.95rem;
  font-weight: 600;
  border: 1px solid transparent;
  box-shadow: var(--shadow-sm);
  transition: background-color 140ms ease;
}

.cta:hover {
  background: var(--accent-hover);
}

.section {
  margin-bottom: 2.5rem;
}

.section h2 {
  margin: 0 0 1rem;
  font-size: 1.4rem;
  letter-spacing: -0.02em;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1.25rem;
}

.card {
  background: var(--surface-elevated);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 1.35rem;
  box-shadow: var(--shadow-sm);
}

.card h3 {
  margin: 0 0 0.45rem;
  font-size: 1.05rem;
}

.card p {
  margin: 0;
  color: var(--muted);
  font-size: 0.95rem;
}

.lead-form {
  max-width: 560px;
  background: var(--surface-elevated);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 1.75rem;
  box-shadow: var(--shadow-sm);
}

.lead-form .field {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  margin-bottom: 1rem;
}

.lead-form label {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--text);
}

.lead-form input,
.lead-form textarea {
  width: 100%;
  padding: 0.65rem 0.85rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.95rem;
}

.lead-form textarea {
  min-height: 6.5rem;
  resize: vertical;
}

.lead-form input:focus,
.lead-form textarea:focus {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.lead-form button[type="submit"] {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.7rem 1.35rem;
  border-radius: var(--radius-sm);
  border: 0;
  background: var(--accent);
  color: var(--accent-contrast);
  font: inherit;
  font-size: 0.95rem;
  font-weight: 600;
  cursor: pointer;
}

.lead-form button[type="submit"]:hover {
  background: var(--accent-hover);
}

.hp-field {
  position: absolute;
  left: -10000px;
  width: 1px;
  height: 1px;
  overflow: hidden;
}

.notice {
  padding: 0.85rem 1rem;
  border-radius: var(--radius-sm);
  margin-bottom: 1rem;
  font-size: 0.92rem;
  font-weight: 500;
}

.notice.success {
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  color: var(--success);
}

.notice.error {
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: var(--danger);
}

.site-footer {
  border-top: 1px solid var(--border);
  padding: 1.75rem 0;
  color: var(--muted);
  font-size: 0.88rem;
}
`

const pageHTMLTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Route.Title}} — {{.Site.Name}}</title>
  <link rel="stylesheet" href="/static/theme.css">
  <link rel="stylesheet" href="/static/app.css">
</head>
<body>
  <header class="site-header">
    <div class="container">
      <a class="brand" href="/">{{.Site.Name}}</a>
      <nav class="site-nav" aria-label="Primary">
        {{range .Site.Navigation}}
        <a href="{{.Path}}"{{if eq .Path $.Route.Path}} aria-current="page"{{end}}>{{.Label}}</a>
        {{end}}
      </nav>
    </div>
  </header>
  <main class="site-main">
    <div class="container">
      <section class="hero">
        <span class="badge">{{.Route.Kind}}</span>
        <h1>{{.Route.Title}}</h1>
        <p>{{.Site.Title}}</p>
        {{if .Site.Form}}
        <a class="cta" href="{{.Site.Form.Endpoint}}">Get in touch</a>
        {{end}}
      </section>

      {{if .Site.Blocks}}
      <section class="section">
        <div class="grid">
          {{range .Site.Blocks}}
          <article class="card">
            <h3>{{if .Headline}}{{.Headline}}{{else}}{{.ItemID}}{{end}}</h3>
            {{if .Body}}<p>{{.Body}}</p>{{end}}
          </article>
          {{end}}
        </div>
      </section>
      {{end}}

      {{if and .ShowForm .Site.Form}}
      <section class="section">
        <h2>Contact</h2>
        {{if .Status}}<div class="notice success">{{.Status}}</div>{{end}}
        {{if .Error}}<div class="notice error">{{.Error}}</div>{{end}}
        <form class="lead-form" method="post" action="{{.Site.Form.Endpoint}}">
          {{if .Site.Form.HoneypotField}}
          <div class="hp-field" aria-hidden="true">
            <label for="hp-{{.Site.Form.HoneypotField}}">Leave empty</label>
            <input id="hp-{{.Site.Form.HoneypotField}}" name="{{.Site.Form.HoneypotField}}" type="text" tabindex="-1" autocomplete="off">
          </div>
          {{end}}
          {{range .Site.Form.Fields}}
          <div class="field">
            <label for="f-{{.Name}}">{{.Label}}{{if .Required}} *{{end}}</label>
            {{if eq .InputType "textarea"}}
            <textarea id="f-{{.Name}}" name="{{.Name}}"{{if .Required}} required{{end}}></textarea>
            {{else}}
            <input id="f-{{.Name}}" name="{{.Name}}" type="{{.InputType}}"{{if .Required}} required{{end}}>
            {{end}}
          </div>
          {{end}}
          <button type="submit">{{.Site.Form.SubmitLabel}}</button>
        </form>
      </section>
      {{end}}
    </div>
  </main>
  <footer class="site-footer">
    <div class="container">{{.Site.Name}} — Server-rendered static &amp; Entity SSR</div>
  </footer>
</body>
</html>
`

const mainGoTemplate = `package main

import (
	"log"
	"net/http"
	"os"

	"__MODULE__/internal/web"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	handler, err := web.NewHandler()
	if err != nil {
		log.Fatalf("init web handler: %v", err)
	}
	log.Printf("listening on http://%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
`

const webGoTemplate = `package web

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"sync"
)

//go:embed assets/* static/*
var content embed.FS

const strictCSP = "default-src 'none'; style-src 'self'; img-src 'self' data:; form-action 'self'; frame-ancestors 'none'; base-uri 'self'"

type SiteConfig struct {
	ProjectID   string         "json:\"projectId\""
	Name        string         "json:\"name\""
	Title       string         "json:\"title\""
	ModelName   string         "json:\"modelName,omitempty\""
	Fingerprint string         "json:\"fingerprint,omitempty\""
	Routes      []RouteSpec    "json:\"routes\""
	Navigation  []NavSpec      "json:\"navigation\""
	Form        *FormSpec      "json:\"form,omitempty\""
	Blocks      []BlockSummary "json:\"blocks,omitempty\""
}

type RouteSpec struct {
	Path       string "json:\"path\""
	Title      string "json:\"title\""
	Kind       string "json:\"kind\""
	Collection string "json:\"collection,omitempty\""
	Slug       string "json:\"slug,omitempty\""
}

type NavSpec struct {
	Label string "json:\"label\""
	Path  string "json:\"path\""
}

type FormSpec struct {
	Collection     string          "json:\"collection\""
	Endpoint       string          "json:\"endpoint\""
	HoneypotField  string          "json:\"honeypotField,omitempty\""
	SubmitLabel    string          "json:\"submitLabel\""
	SuccessMessage string          "json:\"successMessage\""
	Fields         []FormFieldSpec "json:\"fields\""
}

type FormFieldSpec struct {
	Name      string "json:\"name\""
	Label     string "json:\"label\""
	InputType string "json:\"inputType\""
	Required  bool   "json:\"required\""
}

type BlockSummary struct {
	ItemID   string "json:\"itemId\""
	Variant  string "json:\"variant,omitempty\""
	Headline string "json:\"headline,omitempty\""
	Body     string "json:\"body,omitempty\""
}

type pageView struct {
	Site     SiteConfig
	Route    RouteSpec
	Status   string
	Error    string
	ShowForm bool
}

type Server struct {
	site     SiteConfig
	routeMap map[string]RouteSpec
	tmpl     *template.Template
	mu       sync.Mutex
	leads    []map[string]string
}

func NewHandler() (http.Handler, error) {
	raw, err := content.ReadFile("assets/site.json")
	if err != nil {
		return nil, err
	}
	var cfg SiteConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	tmpl, err := template.ParseFS(content, "assets/page.html")
	if err != nil {
		return nil, err
	}
	rm := make(map[string]RouteSpec, len(cfg.Routes))
	for _, r := range cfg.Routes {
		rm[r.Path] = r
	}
	s := &Server{site: cfg, routeMap: rm, tmpl: tmpl}

	staticFS, err := fs.Sub(content, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/api/v1/entity/status", s.handleStatus)
	mux.HandleFunc("/", s.handlePage)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", strictCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	}), nil
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":          true,
		"model":       s.site.ModelName,
		"fingerprint": s.site.Fingerprint,
		"routes":      len(s.site.Routes),
	})
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	if s.site.Form != nil && r.Method == http.MethodPost && r.URL.Path == s.site.Form.Endpoint {
		s.handleFormPost(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	route, ok := s.routeMap[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	showForm := s.site.Form != nil && (r.URL.Path == s.site.Form.Endpoint || r.URL.Path == "/")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tmpl.ExecuteTemplate(w, "page.html", pageView{Site: s.site, Route: route, ShowForm: showForm})
}

func (s *Server) handleFormPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form body", http.StatusBadRequest)
		return
	}
	form := s.site.Form
	if form.HoneypotField != "" && strings.TrimSpace(r.FormValue(form.HoneypotField)) != "" {
		w.WriteHeader(http.StatusCreated)
		return
	}
	record := make(map[string]string, len(form.Fields))
	var missing []string
	for _, f := range form.Fields {
		val := strings.TrimSpace(r.FormValue(f.Name))
		if f.Required && val == "" {
			missing = append(missing, f.Name)
		}
		record[f.Name] = val
	}
	route := s.routeMap[form.Endpoint]
	if route.Path == "" {
		route = RouteSpec{Path: form.Endpoint, Title: "Contact", Kind: "static"}
	}
	if len(missing) > 0 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = s.tmpl.ExecuteTemplate(w, "page.html", pageView{
			Site:     s.site,
			Route:    route,
			ShowForm: true,
			Error:    "Missing required fields: " + strings.Join(missing, ", "),
		})
		return
	}
	s.mu.Lock()
	s.leads = append(s.leads, record)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = s.tmpl.ExecuteTemplate(w, "page.html", pageView{
		Site:     s.site,
		Route:    route,
		ShowForm: true,
		Status:   form.SuccessMessage,
	})
}
`

const webTestGoTemplate = `package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"__MODULE__/internal/web"
)

func TestRoutesStaticCSSAndContactForm(t *testing.T) {
	h, err := web.NewHandler()
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "form-action 'self'") {
		t.Fatalf("missing strict CSP header: %q", csp)
	}

	cssRec := httptest.NewRecorder()
	h.ServeHTTP(cssRec, httptest.NewRequest(http.MethodGet, "/static/app.css", nil))
	if cssRec.Code != http.StatusOK || !strings.Contains(cssRec.Body.String(), ".lead-form") {
		t.Fatalf("GET /static/app.css failed: code=%d", cssRec.Code)
	}

	notFound := httptest.NewRecorder()
	h.ServeHTTP(notFound, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("GET /does-not-exist = %d, want 404", notFound.Code)
	}

	statusRec := httptest.NewRecorder()
	h.ServeHTTP(statusRec, httptest.NewRequest(http.MethodGet, "/api/v1/entity/status", nil))
	if statusRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/entity/status = %d, want 200", statusRec.Code)
	}

	emptyPost := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(""))
	emptyPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	emptyRec := httptest.NewRecorder()
	h.ServeHTTP(emptyRec, emptyPost)
	if emptyRec.Code != http.StatusUnprocessableEntity && emptyRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("empty POST /contact = %d", emptyRec.Code)
	}

	if emptyRec.Code == http.StatusUnprocessableEntity {
		vals := url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "message": {"Hello"}}
		okPost := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(vals.Encode()))
		okPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		okRec := httptest.NewRecorder()
		h.ServeHTTP(okRec, okPost)
		if okRec.Code != http.StatusCreated {
			t.Fatalf("valid POST /contact = %d, want 201", okRec.Code)
		}
	}
}
`
