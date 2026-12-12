package web

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna"
	"gitlab.com/shaninalex/lumna/app/platform/config"
)

// RegisterSPA serves the Angular app for every route the backend does not own.
func RegisterSPA(cfg config.Interface, router *gin.Engine) {
	devServer := ""
	if cfg.Env() == config.EnvironmentDev {
		devServer = "http://localhost:4200" // default Angular dev url
	}

	var build fs.FS
	if static := lumna.StaticFS("resources/frontend_build"); static != nil {
		if sub, err := fs.Sub(static, "dist/browser"); err == nil {
			build = sub
		}
	}

	router.NoRoute(SPAHandler(build, devServer))
}

func SPAHandler(build fs.FS, devServer string) gin.HandlerFunc {
	return newSPA(build, devServer).handle
}

type spa struct {
	build     fs.FS // nil when the binary embeds no build
	files     http.Handler
	devServer string // empty outside env=dev
	client    *http.Client
}

func newSPA(build fs.FS, devServer string) *spa {
	s := &spa{
		build:     build,
		devServer: strings.TrimSuffix(devServer, "/"),
		client:    &http.Client{Timeout: 500 * time.Millisecond},
	}
	if build != nil {
		s.files = http.FileServer(http.FS(build))
	}
	return s
}

func (s *spa) handle(c *gin.Context) {
	path := c.Request.URL.Path
	method := c.Request.Method
	if isBackendPath(path) || (method != http.MethodGet && method != http.MethodHead) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	if s.isBuildFile(path) {
		s.files.ServeHTTP(c.Writer, c.Request)
		return
	}

	// Any other path is an Angular route (/app/w/1/p/1/board/...): the app
	// resolves it in the browser, so every one of them gets index.html.
	s.serveIndex(c)
}

func (s *spa) isBuildFile(path string) bool {
	name := strings.TrimPrefix(path, "/")
	if s.build == nil || name == "" || !fs.ValidPath(name) {
		return false
	}
	info, err := fs.Stat(s.build, name)
	return err == nil && !info.IsDir()
}

// serveIndex writes the page itself instead of going through http.FileServer:
// the file server redirects any request for index.html to "./", which on a
// deep link is the same URL again, an endless redirect loop.
func (s *spa) serveIndex(c *gin.Context) {
	if s.devServer != "" {
		if page, ok := s.devIndex(c.Request.Context()); ok {
			c.Header("Cache-Control", "no-cache")
			c.Data(http.StatusOK, "text/html; charset=utf-8", page)
			return
		}
	}

	if s.build != nil {
		if page, err := fs.ReadFile(s.build, "index.html"); err == nil {
			c.Header("Cache-Control", "no-cache")
			c.Data(http.StatusOK, "text/html; charset=utf-8", page)
			return
		}
	}

	c.String(http.StatusServiceUnavailable,
		"The frontend is not available: start the Angular dev server (make run_frontend) or build it (make build).")
}

// devIndex fetches index.html from the Angular dev server and points its
// scripts and stylesheets at the dev server. ok is false when the dev server
// is not running.
func (s *spa) devIndex(ctx context.Context) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.devServer+"/", nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("Accept", "text/html")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}

	page, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false
	}
	return rewriteAssetURLs(page, s.devServer), true
}

var (
	assetTag  = regexp.MustCompile(`(?i)<(?:script|link)\b[^>]*>`)
	assetAttr = regexp.MustCompile(`(?i)\b(src|href)\s*=\s*"([^"]*)"`)
)

// rewriteAssetURLs makes the relative src and href of <script> and <link> tags
// absolute against origin. <base href> is left alone: the Angular router reads
// it, and it must stay on the backend origin.
func rewriteAssetURLs(page []byte, origin string) []byte {
	base, err := url.Parse(origin + "/")
	if err != nil {
		return page
	}

	return assetTag.ReplaceAllFunc(page, func(tag []byte) []byte {
		return assetAttr.ReplaceAllFunc(tag, func(attr []byte) []byte {
			m := assetAttr.FindSubmatch(attr)
			ref, err := url.Parse(string(m[2]))
			if err != nil || ref.IsAbs() || ref.Host != "" || strings.HasPrefix(string(m[2]), "#") {
				return attr
			}
			return []byte(string(m[1]) + `="` + base.ResolveReference(ref).String() + `"`)
		})
	})
}

func isBackendPath(path string) bool {
	for _, prefix := range []string{"/api/", "/ws/", "/assets/", "/api-docs/", "/invitation/", "/setup/"} {
		if path == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
