package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authsession "github.com/vinylhousegarage/idpproxy/internal/auth/session"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/github/apierror"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/github/callback"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/github/login"
	githubme "github.com/vinylhousegarage/idpproxy/internal/oauth/github/me"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/github/user"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/google/loginfirebase"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/google/me"
	"github.com/vinylhousegarage/idpproxy/internal/system/health"
)

func RegisterRoutes(r *gin.Engine, d RouterDeps) {
	if d.GitHubAPI == nil ||
		d.GitHubOAuth == nil ||
		d.GitHubCallback == nil ||
		d.GitHubMe == nil ||
		d.SessionValidator == nil ||
		d.AdminUserID == "" ||
		d.IDPProxyToken == nil ||
		d.WhoAmI == nil ||
		d.Logout == nil ||
		d.ClientRegistration == nil ||
		d.Google == nil ||
		d.Logger == nil ||
		d.System == nil {
		panic("router: missing dependencies")
	}

	r.Use(apierror.ErrorLogger(d.Logger))

	if d.FS != nil {
		r.GET("/", func(c *gin.Context) {
			c.FileFromFS("root.html", http.FS(d.FS))
		})
		r.GET("/privacy", func(c *gin.Context) {
			c.FileFromFS("privacy.html", http.FS(d.FS))
		})
		r.GET("/terms", func(c *gin.Context) {
			c.FileFromFS("terms.html", http.FS(d.FS))
		})
	}

	// GitHub
	login.RegisterRoutes(r, d.GitHubOAuth)
	callback.RegisterRoutes(r, d.GitHubCallback)
	user.RegisterRoutes(r, d.GitHubAPI)
	githubme.RegisterRoutes(
		r,
		d.GitHubMe,
		d.SessionValidator,
	)

	// IDP Proxy
	r.POST("/oauth/token", gin.WrapH(d.IDPProxyToken))
	r.GET(
		"/whoami",
		authsession.RequireSession(d.SessionValidator),
		d.WhoAmI.Serve,
	)
	r.POST("/logout", gin.WrapH(d.Logout))
	r.POST(
		"/clients",
		authsession.RequireSession(d.SessionValidator),
		authsession.RequireAdmin(d.AdminUserID),
		gin.WrapH(d.ClientRegistration),
	)

	// Google
	loginfirebase.RegisterRoutes(r, d.Google)
	me.RegisterRoutes(r, d.Google)

	// System
	health.RegisterRoutes(r, d.System)
}
