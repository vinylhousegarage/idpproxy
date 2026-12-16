package router

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	authsession "github.com/vinylhousegarage/idpproxy/internal/auth/session"
	"github.com/vinylhousegarage/idpproxy/internal/deps"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/github/callback"
	githubme "github.com/vinylhousegarage/idpproxy/internal/oauth/github/me"
	clienthandler "github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client/handler"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/logout"
	idpproxytoken "github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/token"
	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/whoami"
)

type fakeSessionValidator struct{}

func (fakeSessionValidator) Validate(
	_ context.Context,
	_ string,
) (*authsession.Session, error) {
	return nil, nil
}

type fakeSessionInvalidator struct{}

func (fakeSessionInvalidator) Invalidate(
	_ context.Context,
	_ string,
) (*authsession.Session, error) {
	return &authsession.Session{}, nil
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("registers GitHub callback route", func(t *testing.T) {
		r := gin.New()

		require.NotPanics(t, func() {
			RegisterRoutes(r, testRouterDeps())
		})

		require.True(
			t,
			hasRoute(r.Routes(), "GET", "/oauth/github/callback"),
			"GitHub callback route was not registered",
		)
	})

	t.Run("registers IDP proxy token route", func(t *testing.T) {
		r := gin.New()

		require.NotPanics(t, func() {
			RegisterRoutes(r, testRouterDeps())
		})

		require.True(
			t,
			hasRoute(r.Routes(), "POST", "/oauth/token"),
			"IDP proxy token route was not registered",
		)
	})

	t.Run("registers whoami route", func(t *testing.T) {
		r := gin.New()

		require.NotPanics(t, func() {
			RegisterRoutes(r, testRouterDeps())
		})

		require.True(
			t,
			hasRoute(r.Routes(), "GET", "/whoami"),
			"WhoAmI route was not registered",
		)
	})

	t.Run("registers logout route", func(t *testing.T) {
		r := gin.New()

		require.NotPanics(t, func() {
			RegisterRoutes(r, testRouterDeps())
		})

		require.True(
			t,
			hasRoute(r.Routes(), "POST", "/logout"),
			"logout route was not registered",
		)
	})

	t.Run("registers client registration route", func(t *testing.T) {
		r := gin.New()

		require.NotPanics(t, func() {
			RegisterRoutes(r, testRouterDeps())
		})

		require.True(
			t,
			hasRoute(r.Routes(), "POST", "/clients"),
			"client registration route was not registered",
		)
	})

	t.Run("panics when GitHub callback handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.GitHubCallback = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when GitHub me handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.GitHubMe = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when session validator is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.SessionValidator = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when admin user ID is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.AdminUserID = ""

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when IDP proxy token handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.IDPProxyToken = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when whoami handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.WhoAmI = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when logout handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.Logout = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})

	t.Run("panics when client registration handler is missing", func(t *testing.T) {
		r := gin.New()
		d := testRouterDeps()
		d.ClientRegistration = nil

		require.PanicsWithValue(
			t,
			"router: missing dependencies",
			func() {
				RegisterRoutes(r, d)
			},
		)
	})
}

func testRouterDeps() RouterDeps {
	return RouterDeps{
		GitHubAPI:        &deps.GitHubAPIDependencies{},
		GitHubOAuth:      &deps.GitHubOAuthDependencies{},
		GitHubCallback:   &callback.GitHubCallbackHandler{},
		GitHubMe:         &githubme.GitHubMeHandler{},
		SessionValidator: fakeSessionValidator{},
		AdminUserID:      "admin-user-123",
		IDPProxyToken:    &idpproxytoken.Handler{},
		WhoAmI:           &whoami.WhoAmIHandler{},
		Logout: logout.NewHandler(
			fakeSessionInvalidator{},
		),
		ClientRegistration: clienthandler.NewHandler(nil),
		Google:             &deps.GoogleDependencies{},
		Logger:             zap.NewNop(),
		System:             &deps.SystemDependencies{},
	}
}

func hasRoute(
	routes []gin.RouteInfo,
	method string,
	path string,
) bool {
	for _, route := range routes {
		if route.Method == method && route.Path == path {
			return true
		}
	}

	return false
}
