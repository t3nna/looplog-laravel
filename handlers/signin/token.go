package signin

import (
	"crypto/hkdf"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

const (
	cookieName    = "looplog_auth"
	tokenIssuer   = "looplog"
	tokenLifetime = time.Hour
)

func issueCookie(r *web.Request, user *models.User) (*http.Cookie, error) {
	key, err := signingKey(r)
	if err != nil {
		return nil, err
	}

	now := date.Now(r)
	expires := now.Add(tokenLifetime)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		Subject:   user.AuthIdentifier(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	})
	signed, err := token.SignedString(key)
	if err != nil {
		return nil, err
	}

	cookie := authCookie(r)
	cookie.Value = signed
	cookie.Expires = expires
	cookie.MaxAge = int(tokenLifetime / time.Second)
	return cookie, nil
}

func authCookie(r *web.Request) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   strings.HasPrefix(config.From(r).App.URL, "https://"),
	}
}

// User resolves a signed-in user for Laravel's request guard.
func User(r *web.Request) (*models.User, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}

	key, err := signingKey(r)
	if err != nil {
		return nil, err
	}

	claims := new(jwt.RegisteredClaims)
	if _, err := jwt.ParseWithClaims(cookie.Value, claims, func(*jwt.Token) (any, error) {
		return key, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return date.Now(r) }),
	); err != nil || claims.Subject == "" {
		return nil, nil
	}

	return auth.ModelUsers[models.User]{}.Find(r, claims.Subject)
}

func signingKey(r *web.Request) ([]byte, error) {
	encrypter, err := crypt.From(r)
	if err != nil {
		return nil, err
	}

	// Derive a separate signing key from the application's encryption key.
	return hkdf.Key(sha256.New, encrypter.Keys()[0], nil, "Looplog JWT signing", sha256.Size)
}
