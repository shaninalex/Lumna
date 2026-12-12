package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gitlab.com/shaninalex/lumna/app/adapters/api"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/auth"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/bootstrap"
	"gitlab.com/shaninalex/lumna/app/core/secure"
	identityc "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestControllers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Controller Auth Suite")
}

func newTestClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func postJSON(client *http.Client, url string, payload any) *http.Response {
	GinkgoHelper()
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		Expect(err).NotTo(HaveOccurred())
		body = bytes.NewReader(b)
	}
	res, err := client.Post(url, "application/json", body)
	Expect(err).NotTo(HaveOccurred())
	return res
}

func loginClient(client *http.Client, baseURL, email, password string) *http.Cookie {
	GinkgoHelper()
	res := postJSON(client, baseURL+"/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	})
	DeferCleanup(res.Body.Close)
	Expect(res).To(HaveHTTPStatus(http.StatusOK))
	for _, c := range res.Cookies() {
		if c.Name == httpx.CookieSessionDev {
			return c
		}
	}
	Fail("no session cookie returned after login")
	return nil
}

var _ = Describe("Login endpoint", func() {
	var url string

	BeforeEach(func() {
		app := test.NewInstance(GinkgoT())

		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.POST("/", auth.HandleLogin(test.Resolve(app.Core), httpx.CookieConfig{}))

		ts := httptest.NewServer(router)
		DeferCleanup(ts.Close)
		url = ts.URL
	})

	DescribeTable("rejects invalid credentials",
		func(data map[string]string, status int, substr string) {
			res := postJSON(http.DefaultClient, url, data)
			DeferCleanup(res.Body.Close)
			Expect(res).To(HaveHTTPStatus(status))
			bodyBytes, _ := io.ReadAll(res.Body)
			Expect(string(bodyBytes)).Should(ContainSubstring(substr))
		},
		Entry("empty credentials", map[string]string{"email": "", "password": ""}, http.StatusUnauthorized, `"email":"cannot be blank"`),
		Entry("invalid email", map[string]string{"email": "invalid email", "password": ""}, http.StatusUnauthorized, `"email":"must be a valid email address"`),
		Entry("empty pwd", map[string]string{"email": "valid@email.com", "password": ""}, http.StatusUnauthorized, `"password":"cannot be blank"`),
		Entry("unknown user", map[string]string{"email": "valid@email.com", "password": "123"}, http.StatusUnauthorized, `"message":"invalid credentials"`),
	)

	It("sets a single opaque session cookie on valid credentials", func() {
		res := postJSON(http.DefaultClient, url, map[string]string{"email": "test@test.com", "password": "password"})
		DeferCleanup(res.Body.Close)
		Expect(res).To(HaveHTTPStatus(http.StatusOK))

		cookies := res.Cookies()
		Expect(cookies).To(HaveLen(1))
		Expect(cookies[0].Name).To(Equal(httpx.CookieSessionDev))
		Expect(strings.HasPrefix(cookies[0].Value, "lmn_ses_")).To(BeTrue())
		Expect(cookies[0].HttpOnly).To(BeTrue())
		Expect(cookies[0].Path).To(Equal("/"))
		Expect(cookies[0].SameSite).To(Equal(http.SameSiteLaxMode))
	})
})

var _ = Describe("Stateful session lifecycle", func() {
	var (
		app     *bootstrap.Instance
		baseURL string
	)

	BeforeEach(func() {
		app = test.NewInstance(GinkgoT())
		gin.SetMode(gin.TestMode)
		router := gin.New()
		api.RegisterApiRoutes(
			test.Resolve(app.Core),
			app.Bridges.SessionVerifier,
			api.Config{SecureCookies: false},
			router,
		)
		ts := httptest.NewServer(router)
		DeferCleanup(ts.Close)
		baseURL = ts.URL
	})

	It("immediately invalidates the session on logout and is idempotent without a session", func() {
		client := newTestClient()
		ck := loginClient(client, baseURL, "test@test.com", "password")

		res, err := client.Get(baseURL + "/api/v1/user/me")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)
		Expect(res).To(HaveHTTPStatus(http.StatusOK))

		logoutRes := postJSON(client, baseURL+"/api/v1/auth/logout", nil)
		DeferCleanup(logoutRes.Body.Close)
		Expect(logoutRes).To(HaveHTTPStatus(http.StatusOK))
		Expect(logoutRes.Cookies()).To(HaveLen(1))
		Expect(logoutRes.Cookies()[0].Name).To(Equal(httpx.CookieSessionDev))
		Expect(logoutRes.Cookies()[0].MaxAge).To(BeNumerically("<", 0))

		req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/v1/user/me", nil)
		req.AddCookie(&http.Cookie{Name: ck.Name, Value: ck.Value})
		res2, err := http.DefaultClient.Do(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res2.Body.Close)
		Expect(res2).To(HaveHTTPStatus(http.StatusUnauthorized))

		logoutAgain := postJSON(newTestClient(), baseURL+"/api/v1/auth/logout", nil)
		DeferCleanup(logoutAgain.Body.Close)
		Expect(logoutAgain).To(HaveHTTPStatus(http.StatusOK))
	})

	It("rotates existing session on re-login", func() {
		client := newTestClient()
		first := loginClient(client, baseURL, "test@test.com", "password")
		second := loginClient(client, baseURL, "test@test.com", "password")
		Expect(second.Value).NotTo(Equal(first.Value))

		req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/v1/user/me", nil)
		req.AddCookie(&http.Cookie{Name: first.Name, Value: first.Value})
		res, err := http.DefaultClient.Do(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)
		Expect(res).To(HaveHTTPStatus(http.StatusUnauthorized))

		res2, err := client.Get(baseURL + "/api/v1/user/me")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res2.Body.Close)
		Expect(res2).To(HaveHTTPStatus(http.StatusOK))
	})

	It("lists active sessions with is_current and revokes single or all other sessions", func() {
		c1 := newTestClient()
		c2 := newTestClient()
		c3 := newTestClient()
		loginClient(c1, baseURL, "test@test.com", "password")
		loginClient(c2, baseURL, "test@test.com", "password")
		loginClient(c3, baseURL, "test@test.com", "password")

		res, err := c1.Get(baseURL + "/api/v1/sessions")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)
		Expect(res).To(HaveHTTPStatus(http.StatusOK))

		var listResp struct {
			Data []struct {
				ID        int  `json:"id"`
				IsCurrent bool `json:"is_current"`
			} `json:"data"`
		}
		Expect(json.NewDecoder(res.Body).Decode(&listResp)).To(Succeed())
		Expect(listResp.Data).To(HaveLen(3))

		currentCount := 0
		var otherID int
		for _, s := range listResp.Data {
			if s.IsCurrent {
				currentCount++
			} else if otherID == 0 {
				otherID = s.ID
			}
		}
		Expect(currentCount).To(Equal(1))

		revRes := postJSON(c1, baseURL+"/api/v1/sessions/"+itoa(otherID)+"/revoke", nil)
		DeferCleanup(revRes.Body.Close)
		Expect(revRes).To(HaveHTTPStatus(http.StatusOK))

		revOthers := postJSON(c1, baseURL+"/api/v1/sessions/revoke-others", nil)
		DeferCleanup(revOthers.Body.Close)
		Expect(revOthers).To(HaveHTTPStatus(http.StatusOK))

		for _, other := range []*http.Client{c2, c3} {
			r, err := other.Get(baseURL + "/api/v1/user/me")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(r.Body.Close)
			Expect(r).To(HaveHTTPStatus(http.StatusUnauthorized))
		}

		r1, err := c1.Get(baseURL + "/api/v1/user/me")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(r1.Body.Close)
		Expect(r1).To(HaveHTTPStatus(http.StatusOK))
	})

	It("rotates current session and revokes other sessions on password change", func() {
		c1 := newTestClient()
		c2 := newTestClient()
		oldCookie := loginClient(c1, baseURL, "test@test.com", "password")
		loginClient(c2, baseURL, "test@test.com", "password")

		chg := postJSON(c1, baseURL+"/api/v1/user/change-password", map[string]string{
			"current_password": "password",
			"password":         "Str0ng!Pass#2026",
			"password_confirm": "Str0ng!Pass#2026",
		})
		DeferCleanup(chg.Body.Close)
		Expect(chg).To(HaveHTTPStatus(http.StatusOK))
		Expect(chg.Cookies()).To(HaveLen(1))
		Expect(chg.Cookies()[0].Value).NotTo(Equal(oldCookie.Value))

		req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/v1/user/me", nil)
		req.AddCookie(&http.Cookie{Name: oldCookie.Name, Value: oldCookie.Value})
		oldRes, err := http.DefaultClient.Do(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(oldRes.Body.Close)
		Expect(oldRes).To(HaveHTTPStatus(http.StatusUnauthorized))

		c2Res, err := c2.Get(baseURL + "/api/v1/user/me")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(c2Res.Body.Close)
		Expect(c2Res).To(HaveHTTPStatus(http.StatusUnauthorized))

		c1Res, err := c1.Get(baseURL + "/api/v1/user/me")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(c1Res.Body.Close)
		Expect(c1Res).To(HaveHTTPStatus(http.StatusOK))
	})

	It("elevates sudo mode via /api/v1/auth/sudo and rotates the session", func() {
		c := newTestClient()
		first := loginClient(c, baseURL, "test@test.com", "password")

		bad := postJSON(c, baseURL+"/api/v1/auth/sudo", map[string]string{"password": "wrong"})
		DeferCleanup(bad.Body.Close)
		Expect(bad).To(HaveHTTPStatus(http.StatusUnauthorized))

		okRes := postJSON(c, baseURL+"/api/v1/auth/sudo", map[string]string{"password": "password"})
		DeferCleanup(okRes.Body.Close)
		Expect(okRes).To(HaveHTTPStatus(http.StatusOK))
		Expect(okRes.Cookies()).To(HaveLen(1))
		Expect(okRes.Cookies()[0].Value).NotTo(Equal(first.Value))
	})

	It("rate limits repeated failed login attempts with 429", func() {
		for range 10 {
			res := postJSON(http.DefaultClient, baseURL+"/api/v1/auth/login", map[string]string{
				"email":    "test@test.com",
				"password": "wrong-password",
			})
			DeferCleanup(res.Body.Close)
			Expect(res).To(HaveHTTPStatus(http.StatusUnauthorized))
		}

		limited := postJSON(http.DefaultClient, baseURL+"/api/v1/auth/login", map[string]string{
			"email":    "test@test.com",
			"password": "wrong-password",
		})
		DeferCleanup(limited.Body.Close)
		Expect(limited).To(HaveHTTPStatus(http.StatusTooManyRequests))
		body, _ := io.ReadAll(limited.Body)
		Expect(string(body)).To(ContainSubstring(`"code":"RATE_LIMITED"`))
	})

	It("registers and logs in with a 100-character password and rejects passwords over 128 bytes", func() {
		longPwd := strings.Repeat("a", 100)
		_, err := identityc.ExecRegister(context.Background(), app.Core, identityc.Register{
			Email:    "longpwd@test.com",
			FullName: "Long Password User",
			Password: secure.Secret(longPwd),
		})
		Expect(err).NotTo(HaveOccurred())

		c := newTestClient()
		loginClient(c, baseURL, "longpwd@test.com", longPwd)

		tooLong := strings.Repeat("b", 129)
		chg := postJSON(c, baseURL+"/api/v1/user/change-password", map[string]string{
			"current_password": longPwd,
			"password":         tooLong,
			"password_confirm": tooLong,
		})
		DeferCleanup(chg.Body.Close)
		Expect(chg).To(HaveHTTPStatus(http.StatusBadRequest))
		body, _ := io.ReadAll(chg.Body)
		Expect(string(body)).To(ContainSubstring(`"code":"PASSWORD_TOO_LONG"`))
	})
})

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
