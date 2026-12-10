package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const (
	testEmail    = "owner@example.test"
	testPassword = "test password for Looplog"
)

func TestGuestMustSignInToViewDashboard(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestOwnerCanSignInAndOpenDashboard(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	response := client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)
	cookie := response.Cookie("looplog_auth")
	if cookie == nil || !cookie.HttpOnly || cookie.Domain != "" || cookie.MaxAge != 3600 {
		t.Fatal("sign-in must set a one-hour, host-only, HttpOnly cookie")
	}
	if got := len(response.Header.Values("Set-Cookie")); got != 1 {
		t.Errorf("sign-in set %d cookies, want only the authentication cookie", got)
	}

	client.Get("/api/dashboard").AssertOK().AssertSeeHTML(`"habits":[]`)
}

func TestSignInUsesTheSetupPasswordsWhitespacePolicy(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	client.Post("/api/login", credentials("  "+testPassword+"  ")).AssertStatus(http.StatusNoContent)
}

func TestSetupRejectsEmailAddressesThatSignInWouldReject(t *testing.T) {
	client := tests.New(t)
	client.Command("account:create",
		laraveltest.Answer("Email address", strings.Repeat("a", 65)+"@example.test"),
	).AssertFailed().AssertErrorOutputContains("enter a valid email address")

	provisionOwner(client)
}

func TestSignOutRemovesAccessInThisBrowser(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)

	client.Post("/api/logout", nil).AssertStatus(http.StatusNoContent).AssertCookieExpired("looplog_auth")
	client.Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestSignInExpiresAfterOneHour(t *testing.T) {
	client := tests.New(t).WithoutRedirects().FreezeSecond()
	provisionOwner(client)
	client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)

	client.Travel(time.Hour - time.Second).Get("/api/dashboard").AssertOK()
	client.Travel(time.Second).Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestInvalidTokenDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	client.WithCookie("looplog_auth", "invalid-token").Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestTokenWithChangedSignatureDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	response := client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)
	token := response.Cookie("looplog_auth")
	if token == nil {
		t.Fatal("sign-in did not set a token")
	}
	message, signature, ok := strings.Cut(token.Value, ".")
	if !ok {
		t.Fatal("credential was not a signed token")
	}
	payload, signature, ok := strings.Cut(signature, ".")
	if !ok || signature == "" {
		t.Fatal("credential has no signature")
	}
	replacement := "A"
	if signature[0] == 'A' {
		replacement = "B"
	}
	client.SetCookie("looplog_auth", message+"."+payload+"."+replacement+signature[1:])
	client.Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestWrongPasswordDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	client.Post("/api/login", credentials("incorrect password")).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("The email address or password is incorrect.").
		AssertCookieMissing("looplog_auth")
	client.Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestCrossOriginFormsCannotSignInOrOut(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	crossOrigin := client.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("Origin", "http://other.example.test")

	crossOrigin.Post("/api/login", credentials(testPassword)).AssertForbidden()
	crossOrigin.WithHeader("Sec-Fetch-Site", "").Post("/api/login", credentials(testPassword)).AssertForbidden()
	client.Get("/api/dashboard").AssertStatus(http.StatusUnauthorized)
	client.Post("/api/login", credentials(testPassword)).AssertStatus(http.StatusNoContent)
	crossOrigin.Post("/api/logout", nil).AssertForbidden()
	client.Get("/api/dashboard").AssertOK()
}

func TestSetupCommandRejectsASecondAccount(t *testing.T) {
	client := tests.New(t)
	provisionOwner(client)

	client.Command("account:create").AssertFailed().AssertErrorOutputContains("already exists")
}

func provisionOwner(client *laraveltest.Client) {
	client.Command("account:create",
		laraveltest.Answer("Email address", testEmail),
		laraveltest.Answer("Choose a password", testPassword),
		laraveltest.Answer("Confirm password", testPassword),
	).AssertSuccessful()
}

func credentials(password string) url.Values {
	return url.Values{"email": {testEmail}, "password": {password}}
}
