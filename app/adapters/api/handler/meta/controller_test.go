package meta_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gitlab.com/shaninalex/lumna"
	"gitlab.com/shaninalex/lumna/app/adapters/api"
	"gitlab.com/shaninalex/lumna/app/bootstrap"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestMetaController(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Controller Meta Suite")
}

var _ = Describe("GET /api/v1/meta", func() {
	var (
		baseURL string
		build   api.BuildInfo
	)

	BeforeEach(func() {
		build = api.BuildInfo{
			Version:   "v0.42.0",
			Commit:    "36ffa16f",
			BuildDate: "2026-11-23T10:00:00Z",
		}
		app := test.NewInstance(GinkgoT())

		gin.SetMode(gin.TestMode)
		router := gin.New()
		api.RegisterApiRoutes(
			test.Resolve(app.Core),
			app.Bridges.SessionVerifier,
			api.Config{Build: build},
			router,
		)

		ts := httptest.NewServer(router)
		DeferCleanup(ts.Close)
		baseURL = ts.URL
	})

	It("returns build metadata publicly without authentication and sets Cache-Control", func() {
		res, err := http.Get(baseURL + "/api/v1/meta")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)

		Expect(res).To(HaveHTTPStatus(http.StatusOK))
		Expect(res.Header.Get("Cache-Control")).To(Equal("public, max-age=300"))

		var envelope struct {
			Status bool           `json:"status"`
			Data   map[string]any `json:"data"`
			Errors []any          `json:"errors"`
		}
		Expect(json.NewDecoder(res.Body).Decode(&envelope)).To(Succeed())
		Expect(envelope.Status).To(BeTrue())
		Expect(envelope.Errors).To(BeEmpty())
		Expect(envelope.Data).To(Equal(map[string]any{
			"version":    "v0.42.0",
			"commit":     "36ffa16f",
			"build_date": "2026-11-23T10:00:00Z",
		}))
	})

	It("matches the version reported by lumna --version when populated from lumna.BuildVersion", func() {
		version, commit, buildDate := lumna.BuildVersion()
		bInfo := bootstrap.BuildInfo{
			Version:   version,
			Commit:    commit,
			BuildDate: buildDate,
		}

		root, cleanup := bootstrap.NewCLI(bootstrap.Assets{Build: bInfo})
		DeferCleanup(cleanup)

		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs([]string{"--version"})
		Expect(root.Execute()).To(Succeed())

		app := test.NewInstance(GinkgoT())
		gin.SetMode(gin.TestMode)
		router := gin.New()
		api.RegisterApiRoutes(
			test.Resolve(app.Core),
			app.Bridges.SessionVerifier,
			api.Config{
				Build: api.BuildInfo{
					Version:   bInfo.Version,
					Commit:    bInfo.Commit,
					BuildDate: bInfo.BuildDate,
				},
			},
			router,
		)

		ts := httptest.NewServer(router)
		DeferCleanup(ts.Close)

		res, err := http.Get(ts.URL + "/api/v1/meta")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)
		Expect(res).To(HaveHTTPStatus(http.StatusOK))

		var resp struct {
			Status bool `json:"status"`
			Data   struct {
				Version   string `json:"version"`
				Commit    string `json:"commit"`
				BuildDate string `json:"build_date"`
			} `json:"data"`
		}
		Expect(json.NewDecoder(res.Body).Decode(&resp)).To(Succeed())
		Expect(resp.Status).To(BeTrue())
		Expect(resp.Data.Version).To(Equal(version))
		Expect(resp.Data.Commit).To(Equal(commit))
		Expect(resp.Data.BuildDate).To(Equal(buildDate))
		Expect(out.String()).To(ContainSubstring(resp.Data.Version))
		Expect(out.String()).To(ContainSubstring(resp.Data.Commit))
		Expect(out.String()).To(ContainSubstring(resp.Data.BuildDate))
	})
})
