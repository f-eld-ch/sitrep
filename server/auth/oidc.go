package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	httphelper "github.com/zitadel/oidc/v3/pkg/http"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"github.com/google/uuid"
	"github.com/gorilla/securecookie"
	"github.com/labstack/echo/v5"
	"github.com/zitadel/oidc/v3/pkg/client"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

type OIDCClient struct {
	rp           rp.RelyingParty
	logger       *slog.Logger
	secureCookie *securecookie.SecureCookie
	users        outbound.UserRepository
	bootstrap    func(context.Context, string, identity.Actor) error
	userIDClaim  string
}

// WithUserRepository attaches a UserRepository so profiles are upserted on login.
func (o *OIDCClient) WithUserRepository(repo outbound.UserRepository) {
	o.users = repo
}

func (o *OIDCClient) WithFirstUserBootstrap(bootstrap func(context.Context, string, identity.Actor) error) {
	o.bootstrap = bootstrap
}

var ErrUnauthorized = errors.New("unauthorized")

var refreshTokenCookieMaxAge = int((48 * time.Hour).Seconds())

func deriveSecureCookieKeys(key string) ([]byte, []byte) {
	deriveKey := func(master []byte, purpose string) []byte {
		mac := hmac.New(sha256.New, master)
		_, _ = mac.Write([]byte(purpose))

		return mac.Sum(nil)
	}

	hashKey := deriveKey([]byte(key), "securecookie-hash")
	blockKey := deriveKey([]byte(key), "securecookie-block")

	return hashKey, blockKey
}

// DefaultOIDCScopes are requested at login unless the deployment sets its own list (oidc-scopes).
//
// offline_access asks for a refresh token that does not depend on the SSO session of the provider. Providers differ:
// Keycloak refuses a scope that is not assigned to the client (invalid_scope), ZITADEL only issues a refresh token
// when the scope is requested.
const DefaultOIDCScopes = "openid profile email offline_access"

// ParseScopes splits a list of OIDC scopes separated by spaces or commas. It drops duplicates and requires the
// openid scope, without which the request is not an OpenID Connect request. An empty list stands for the default.
func ParseScopes(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		raw = DefaultOIDCScopes
	}

	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	scopes := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))

	for _, f := range fields {
		if seen[f] {
			continue
		}

		seen[f] = true

		scopes = append(scopes, f)
	}

	if !seen["openid"] {
		return nil, errors.New("the OIDC scopes must contain openid")
	}

	return scopes, nil
}

// OIDCOption customises NewOIDC.
type OIDCOption func(*oidcSettings)

type oidcSettings struct {
	scopes      []string
	userIDClaim string
}

// DefaultUserIDClaim is the ID token claim that identifies a user unless the deployment names another one.
const DefaultUserIDClaim = "sub"

// maxSafeInteger is 2^53, the first integer a float64 (how JSON numbers are decoded) cannot tell from its successor.
// Claims at or above it are refused: 2^53 and 2^53+1 decode to the same value.
const maxSafeInteger = 1 << 53

// WithUserIDClaim sets the ID token claim that holds the user identifier. Without it, the standard sub claim is used.
// A token without the claim, or with a claim that is not a non-empty string or an integer, is refused at login.
func WithUserIDClaim(claim string) OIDCOption {
	return func(s *oidcSettings) {
		if c := strings.TrimSpace(claim); c != "" {
			s.userIDClaim = c
		}
	}
}

// userIDFrom returns the user identifier of the ID token claims: the configured claim, or sub by default.
func (o *OIDCClient) userIDFrom(claims *oidc.IDTokenClaims) (string, error) {
	if o.userIDClaim == "" || o.userIDClaim == DefaultUserIDClaim {
		if claims.Subject == "" {
			return "", errors.New("the ID token has no sub claim")
		}

		return claims.Subject, nil
	}

	switch v := claims.Claims[o.userIDClaim].(type) {
	case string:
		if v = strings.TrimSpace(v); v != "" {
			return v, nil
		}
	case float64:
		// JSON numbers arrive as float64: from 2^53 on distinct integers collapse into one value.
		if v == math.Trunc(v) && math.Abs(v) < maxSafeInteger {
			return strconv.FormatInt(int64(v), 10), nil
		}
	}

	return "", fmt.Errorf("the ID token has no usable %q claim", o.userIDClaim)
}

// WithScopes sets the scopes requested at login. Without it, DefaultOIDCScopes are used. An empty list is ignored.
func WithScopes(scopes []string) OIDCOption {
	return func(s *oidcSettings) {
		if len(scopes) > 0 {
			s.scopes = scopes
		}
	}
}

// NewOIDC returns a new OIDCClient
func NewOIDC(
	ctx context.Context, issuer, clientID, clientSecret, redirectURI, key string, opts ...OIDCOption,
) (*OIDCClient, error) {
	var err error

	defaults, _ := ParseScopes(DefaultOIDCScopes)
	settings := oidcSettings{scopes: defaults, userIDClaim: DefaultUserIDClaim}

	for _, opt := range opts {
		opt(&settings)
	}

	hashKey, blockKey := deriveSecureCookieKeys(key)
	s := securecookie.New(hashKey, blockKey)
	s.MaxLength(4 * 4096) // 16KB
	o := &OIDCClient{
		logger:       slog.Default().WithGroup("oidc_client"),
		secureCookie: s,
		userIDClaim:  settings.userIDClaim,
	}
	// enable outgoing request logging
	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}

	cookieHandler := httphelper.NewCookieHandler(hashKey, blockKey, httphelper.WithSameSite(http.SameSiteLaxMode))
	options := []rp.Option{
		rp.WithCookieHandler(cookieHandler),
		rp.WithVerifierOpts(rp.WithIssuedAtOffset(5 * time.Second)),
		rp.WithHTTPClient(client),
		rp.WithLogger(o.logger),
		rp.WithSigningAlgsFromDiscovery(),
		rp.WithPKCE(cookieHandler),
	}

	o.rp, err = rp.NewRelyingPartyOIDC(ctx, issuer, clientID, clientSecret, redirectURI, settings.scopes, options...)

	return o, err
}

// Generates a random state string
func state() string {
	u, err := uuid.NewV7()
	if err != nil {
		return uuid.New().String()
	}

	return u.String()
}

// SignInHandler initiates the authentication /oauth2/sign_in
func (o *OIDCClient) SignInHandler(c *echo.Context) error {
	_, err := o.userInfoFrom(c)
	// if already logged in redirect to main
	if err == nil {
		return c.Redirect(http.StatusFound, "/")
	}

	return echo.WrapHandler(rp.AuthURLHandler(state, o.rp))(c)
}

// CallbackHandler handles the auth callback from route /oauth2/callback
func (o *OIDCClient) CallbackHandler(c *echo.Context) error {
	return echo.WrapHandler(rp.CodeExchangeHandler(rp.UserinfoCallback(o.marshalUserinfo(c)), o.rp))(c)
}

// marshalUserinfo handles the user info response and writes it to the HTTP response.
func (o *OIDCClient) marshalUserinfo(
	c *echo.Context,
) func(w http.ResponseWriter, r *http.Request, tokens *oidc.Tokens[*oidc.IDTokenClaims], state string, rp rp.RelyingParty, info *oidc.UserInfo) {
	return func(w http.ResponseWriter, r *http.Request, tokens *oidc.Tokens[*oidc.IDTokenClaims], state string, rp rp.RelyingParty, info *oidc.UserInfo) {
		if tokens == nil || tokens.IDToken == "" {
			o.logger.WarnContext(r.Context(), "no ID token found in callback")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)

			return
		}

		// Refuse the login before any cookie is set, whether or not profiles are stored.
		if tokens.IDTokenClaims == nil {
			o.logger.WarnContext(r.Context(), "no ID token claims found in callback")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)

			return
		}

		userID, idErr := o.userIDFrom(tokens.IDTokenClaims)
		if idErr != nil {
			o.logger.WarnContext(r.Context(), "failed to read user id from id_token",
				slog.String("claim", o.userIDClaim), slog.String("error", idErr.Error()))
			http.Error(w, "Unauthorized", http.StatusUnauthorized)

			return
		}

		if info != nil {
			// The userinfo endpoint reports sub; the user is known by the configured claim of the ID token instead.
			info.Subject = userID
		}

		if tokens.AccessToken != "" {
			err := o.encodeTokenFrom(c, "access_token", tokens.AccessToken, int(tokens.ExpiresIn))
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}

		if tokens.RefreshToken != "" {
			err := o.encodeTokenFrom(c, "refresh_token", tokens.RefreshToken, refreshTokenCookieMaxAge)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}

		err := o.encodeTokenFrom(c, "id_token", tokens.IDToken, int(tokens.ExpiresIn))
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if o.users != nil && info != nil {
			slog.InfoContext(
				r.Context(),
				"successful OIDC login of user",
				slog.String("name", info.Name),
				slog.String("email", info.Email),
				slog.String("sub", info.Subject),
			)

			first := false

			var err error

			if firstUserRepo, ok := o.users.(outbound.FirstUserRepository); ok {
				first, err = firstUserRepo.UpsertAndReportFirst(r.Context(), info.Subject, info.Email, info.Name)
			} else {
				err = o.users.Upsert(r.Context(), info.Subject, info.Email, info.Name)
			}

			if err != nil {
				o.logger.ErrorContext(
					r.Context(),
					"failed to upsert user on login",
					slog.String("sub", info.Subject),
					slog.String("error", err.Error()),
				)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)

				return
			}

			if first && o.bootstrap != nil {
				if err := o.bootstrap(
					r.Context(),
					info.Subject,
					identity.Actor{Sub: info.Subject, Email: info.Email, Name: info.Name},
				); err != nil {
					o.logger.ErrorContext(
						r.Context(),
						"failed to bootstrap first system admin",
						slog.String("sub", info.Subject),
						slog.String("error", err.Error()),
					)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)

					return
				}

				slog.InfoContext(
					r.Context(),
					"first user bootstrapped as system admin",
					slog.String("sub", info.Subject),
					slog.String("role", "system_admin"),
				)
			}
		}

		http.Redirect(w, r, "/", http.StatusFound)
	}
}

// SignOutHandler handles the signout /oauth2/sign_out
func (o *OIDCClient) SignOutHandler(c *echo.Context) error {
	cookie, err := o.secureCookie.Encode("id_token", "")
	if err != nil {
		o.logger.ErrorContext(c.Request().Context(), "failed to encode id token", slog.String("error", err.Error()))
		http.Error(c.Response(), "Internal Server Error", http.StatusInternalServerError)

		return nil
	}

	c.SetCookie(&http.Cookie{
		Name:     "id_token",
		Value:    cookie,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    cookie,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    cookie,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	return c.Redirect(http.StatusFound, "/")
}

// UserInfoHandler retrieves user information from the ID token and returns it as JSON.
func (o *OIDCClient) UserInfoHandler(c *echo.Context) error {
	userInfo, err := o.userInfoFrom(c)
	if err != nil {
		if !errors.Is(err, ErrUnauthorized) {
			o.logger.ErrorContext(c.Request().Context(), "failed to get user info", slog.String("error", err.Error()))
		}

		return c.JSON(http.StatusUnauthorized, "Unauthorized")
	}

	return c.JSON(http.StatusOK, userInfo)
}

func (o *OIDCClient) userInfoFrom(c *echo.Context) (*UserInfo, error) {
	idToken := o.decodedTokenFrom(c, "id_token")
	if idToken == "" {
		return nil, ErrUnauthorized
	}

	accessToken := o.decodedTokenFrom(c, "access_token")
	refreshToken := o.decodedTokenFrom(c, "refresh_token")

	claims := &oidc.IDTokenClaims{}

	_, err := oidc.ParseToken(idToken, claims)
	if err != nil {
		o.logger.ErrorContext(c.Request().Context(), "failed to parse id_token", slog.String("error", err.Error()))
		return nil, ErrUnauthorized
	}

	if claims.GetExpiration().Before(time.Now()) {
		o.logger.Info(
			"id_token is expired",
			slog.String("expiration", claims.GetExpiration().String()),
			slog.String("email", claims.Email),
			slog.String("sub", claims.Subject),
			slog.String("session_id", claims.SessionID),
		)

		return nil, ErrUnauthorized
	}

	// Refresh the ID token if it is expiring within 15 minutes
	if refreshToken != "" && claims.GetExpiration().Before(time.Now().Add(15*time.Minute)) {
		o.logger.Info(
			"id_token is expiring soon, refreshing token",
			slog.String("expiration", claims.GetExpiration().String()),
			slog.String("email", claims.Email),
			slog.String("sub", claims.Subject),
			slog.String("session_id", claims.SessionID),
		)

		assertion := ""
		if o.rp.Signer() != nil {
			assertion, err = client.SignedJWTProfileAssertion(
				o.rp.OAuthConfig().ClientID,
				[]string{o.rp.Issuer(), o.rp.OAuthConfig().Endpoint.TokenURL},
				time.Hour,
				o.rp.Signer(),
			)
			if err != nil {
				o.logger.ErrorContext(
					c.Request().Context(),
					"failed to create client assertion",
					slog.String("error", err.Error()),
				)
			}
		}

		tokens, err := rp.RefreshTokens[*oidc.IDTokenClaims](
			c.Request().Context(),
			o.rp,
			refreshToken,
			assertion,
			oidc.ClientAssertionTypeJWTAssertion,
		)
		if err != nil {
			o.logger.Error("failed to refresh token", slog.String("error", err.Error()))
			return nil, ErrUnauthorized
		}

		if tokens.IDToken == "" {
			o.logger.Error("no id_token returned from refresh")
			return nil, ErrUnauthorized
		}

		err = o.encodeTokenFrom(c, "id_token", tokens.IDToken, int(tokens.ExpiresIn))
		if err != nil {
			o.logger.Error("failed to encode refreshed id_token", slog.String("error", err.Error()))
			return nil, ErrUnauthorized
		}

		idToken = tokens.IDToken

		// parse into fresh claims: a claim the refreshed token omits must not survive from the old token
		claims = &oidc.IDTokenClaims{}

		_, err = oidc.ParseToken(idToken, claims)
		if err != nil {
			o.logger.Error("failed to parse id_token", slog.String("error", err.Error()))
			return nil, ErrUnauthorized
		}

		if tokens.AccessToken != "" {
			err := o.encodeTokenFrom(c, "access_token", tokens.AccessToken, int(tokens.ExpiresIn))
			if err != nil {
				o.logger.Error("failed to encode refreshed access_token", slog.String("error", err.Error()))
				return nil, ErrUnauthorized
			}

			accessToken = tokens.AccessToken
		}

		if tokens.RefreshToken != "" {
			err := o.encodeTokenFrom(c, "refresh_token", tokens.RefreshToken, refreshTokenCookieMaxAge)
			if err != nil {
				o.logger.Error("failed to encode refreshed refresh_token", slog.String("error", err.Error()))
				return nil, ErrUnauthorized
			}

			refreshToken = tokens.RefreshToken
		}
	}

	userID, err := o.userIDFrom(claims)
	if err != nil {
		o.logger.ErrorContext(c.Request().Context(), "failed to read user id from id_token",
			slog.String("claim", o.userIDClaim), slog.String("error", err.Error()))

		return nil, ErrUnauthorized
	}

	return &UserInfo{
		Name:              claims.Name,
		User:              userID,
		Email:             claims.Email,
		PreferredUsername: claims.PreferredUsername,
		IDToken:           idToken,
		AccessToken:       accessToken,
		RefreshToken:      refreshToken,
		SessionID:         claims.SessionID,
	}, nil
}

func (o *OIDCClient) decodedTokenFrom(c *echo.Context, cookiename string) string {
	cookie, err := c.Cookie(cookiename)
	if err != nil || cookie.Value == "" {
		return ""
	}

	// Decode the cookie value
	decodedCookie := ""

	err = o.secureCookie.Decode(cookiename, cookie.Value, &decodedCookie)
	if err != nil {
		o.logger.Error(
			"failed to decode cookie",
			slog.String("cookie_name", cookiename),
			slog.String("error", err.Error()),
		)

		return ""
	}

	return decodedCookie
}

func (o *OIDCClient) encodeTokenFrom(c *echo.Context, cookiename, value string, expiresIn int) error {
	encodedToken, err := o.secureCookie.Encode(cookiename, value)
	if err != nil {
		o.logger.Error("failed to encode id token", slog.String("error", err.Error()))
		return errors.New("failed to encode id token")
	}

	c.SetCookie(&http.Cookie{
		Name:     cookiename,
		Value:    encodedToken,
		Path:     "/",
		MaxAge:   expiresIn,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// Middleware: require valid ID token with JWKS signature verification.
func (o *OIDCClient) RequireLogin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		userInfo, err := o.userInfoFrom(c)
		if err != nil {
			o.logger.Error("failed to get user info", slog.String("error", err.Error()))
			return c.JSON(http.StatusUnauthorized, "Unauthorized")
		}

		// Verify the ID token signature against the issuer's JWKS. This is the
		// check that Hasura used to perform (HASURA_GRAPHQL_JWT_SECRET with jwk_url);
		// removing Hasura means we must do it ourselves.
		if _, err := rp.VerifyIDToken[*oidc.IDTokenClaims](
			c.Request().Context(),
			userInfo.IDToken,
			o.rp.IDTokenVerifier(),
		); err != nil {
			o.logger.Error("ID token signature verification failed", slog.String("error", err.Error()))
			return c.JSON(http.StatusUnauthorized, "Unauthorized")
		}

		c.Set("id_token", userInfo.IDToken)
		c.Set("access_token", userInfo.AccessToken)
		c.Set("refresh_token", userInfo.RefreshToken)
		c.Set("user_info", userInfo)

		// Bridge identity into context.Context so gqlgen resolvers (which receive
		// context.Context, not echo.Context) can access the authenticated actor.
		actor := identity.Actor{
			Sub:   userInfo.User,
			Email: userInfo.Email,
			Name:  userInfo.Name,
		}
		ctx := identity.WithActor(c.Request().Context(), actor)
		c.SetRequest(c.Request().WithContext(ctx))

		span := trace.SpanFromContext(c.Request().Context())
		span.SetAttributes(
			semconv.UserEmail(userInfo.Email),
			semconv.UserID(userInfo.User),
			semconv.SessionID(userInfo.SessionID),
		)

		return next(c)
	}
}
