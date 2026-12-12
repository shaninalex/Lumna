package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gitlab.com/shaninalex/lumna/app/adapters/web"
)

func TestWeb(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Web Suite")
}

const buildIndex = `<!doctype html><html><head><base href="/"><link rel="stylesheet" href="styles-ABC.css"></head>` +
	`<body><lu-root></lu-root><script src="main-ABC.js" type="module"></script></body></html>`

func testBuild() fstest.MapFS {
	return fstest.MapFS{
		"index.html":   {Data: []byte(buildIndex)},
		"main-ABC.js":  {Data: []byte("console.log('build')")},
		"images/x.svg": {Data: []byte("<svg/>")},
	}
}

func spaRouter(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	router.NoRoute(handler)
	return router
}

func get(router http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

var _ = Describe("SPA", func() {
	Context("with the embedded build only", func() {
		var router *gin.Engine

		BeforeEach(func() {
			router = spaRouter(web.SPAHandler(testBuild(), ""))
		})

		DescribeTable("serves index.html for Angular routes without redirecting",
			func(path string) {
				w := get(router, path)
				Expect(w.Code).To(Equal(http.StatusOK), "Location: %s", w.Header().Get("Location"))
				Expect(w.Body.String()).To(Equal(buildIndex))
				Expect(w.Header().Get("Cache-Control")).To(Equal("no-cache"))
			},
			Entry("root", "/"),
			Entry("deep link with trailing slash", "/app/w/1/p/1/board/"),
			Entry("deep link", "/app/w/1/p/1/board/2"),
			Entry("auth page", "/auth/login"),
			Entry("build directory", "/images"),
		)

		It("serves build files", func() {
			w := get(router, "/main-ABC.js")
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Body.String()).To(Equal("console.log('build')"))
		})

		DescribeTable("answers 404 on unknown backend paths",
			func(path string) {
				Expect(get(router, path).Code).To(Equal(http.StatusNotFound))
			},
			Entry("api", "/api/v1/unknown"),
			Entry("websocket", "/ws/x"),
			Entry("assets", "/assets/missing.css"),
		)

		It("does not shadow registered routes", func() {
			Expect(get(router, "/api/v1/ping").Body.String()).To(Equal("pong"))
		})

		It("answers 404 on non-GET requests", func() {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/app", nil))
			Expect(w.Code).To(Equal(http.StatusNotFound))
		})
	})

	Context("with the Angular dev server running", func() {
		var (
			router *gin.Engine
			devURL string
		)

		BeforeEach(func() {
			dev := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`<html><head><base href="/">` +
					`<script type="module" src="/@vite/client"></script>` +
					`<link rel="icon" href="favicon.ico">` +
					`<link href="https://fonts.googleapis.com/css2" rel="stylesheet">` +
					`<link rel="stylesheet" href="styles.css"></head>` +
					`<body><a href="relative">x</a><script src="main.js" type="module"></script></body></html>`))
			}))
			DeferCleanup(dev.Close)
			devURL = dev.URL
			router = spaRouter(web.SPAHandler(testBuild(), devURL))
		})

		It("serves the dev server page with assets pointing at the dev server", func() {
			w := get(router, "/app/w/1/p/1/board/")
			Expect(w.Code).To(Equal(http.StatusOK))

			body := w.Body.String()
			Expect(body).To(ContainSubstring(`src="` + devURL + `/@vite/client"`))
			Expect(body).To(ContainSubstring(`href="` + devURL + `/favicon.ico"`))
			Expect(body).To(ContainSubstring(`href="` + devURL + `/styles.css"`))
			Expect(body).To(ContainSubstring(`src="` + devURL + `/main.js"`))
		})

		It("leaves base href, absolute URLs and non-asset tags alone", func() {
			body := get(router, "/").Body.String()
			Expect(body).To(ContainSubstring(`<base href="/">`))
			Expect(body).To(ContainSubstring(`href="https://fonts.googleapis.com/css2"`))
			Expect(body).To(ContainSubstring(`<a href="relative">`))
		})
	})

	Context("with the Angular dev server stopped", func() {
		It("falls back to the embedded build", func() {
			dev := httptest.NewServer(http.NotFoundHandler())
			devURL := dev.URL
			dev.Close() // nothing listens there now

			w := get(spaRouter(web.SPAHandler(testBuild(), devURL)), "/app/w/1/p/1/board/")
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Body.String()).To(Equal(buildIndex))
		})
	})

	Context("with neither a build nor a dev server", func() {
		It("answers 503", func() {
			w := get(spaRouter(web.SPAHandler(nil, "")), "/app")
			Expect(w.Code).To(Equal(http.StatusServiceUnavailable))
		})
	})
})
