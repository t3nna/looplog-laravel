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

	client.Get("/").AssertRedirect("/login")
}

func TestOwnerCanSignInAndOpenDashboard(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	response := client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	cookie := response.Cookie("looplog_auth")
	if cookie == nil || !cookie.HttpOnly || cookie.Domain != "" || cookie.MaxAge != 3600 {
		t.Fatal("sign-in must set a one-hour, host-only, HttpOnly cookie")
	}
	if got := len(response.Header.Values("Set-Cookie")); got != 1 {
		t.Errorf("sign-in set %d cookies, want only the authentication cookie", got)
	}

	client.Get("/").AssertOK().AssertSee("My habits")
}

func TestSignInUsesTheSetupPasswordsWhitespacePolicy(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	client.Post("/login", credentials("  "+testPassword+"  ")).AssertRedirect("/")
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
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")

	client.Post("/logout", nil).AssertRedirect("/login").AssertCookieExpired("looplog_auth")
	client.Get("/").AssertRedirect("/login")
}

func TestSignInExpiresAfterOneHour(t *testing.T) {
	client := tests.New(t).WithoutRedirects().FreezeSecond()
	provisionOwner(client)
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")

	client.Travel(time.Hour - time.Second).Get("/").AssertOK()
	client.Travel(time.Second).Get("/").AssertRedirect("/login")
}

func TestInvalidTokenDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	client.WithCookie("looplog_auth", "invalid-token").Get("/").AssertRedirect("/login")
}

func TestTokenWithChangedSignatureDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	response := client.Post("/login", credentials(testPassword)).AssertRedirect("/")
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
	client.Get("/").AssertRedirect("/login")
}

func TestWrongPasswordDoesNotGiveAccess(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)

	client.Post("/login", credentials("incorrect password")).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("The email address or password is incorrect.").
		AssertCookieMissing("looplog_auth")
	client.Get("/").AssertRedirect("/login")
}

func TestCrossOriginFormsCannotSignInOrOut(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	provisionOwner(client)
	crossOrigin := client.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("Origin", "http://other.example.test")

	crossOrigin.Post("/login", credentials(testPassword)).AssertForbidden()
	crossOrigin.WithHeader("Sec-Fetch-Site", "").Post("/login", credentials(testPassword)).AssertForbidden()
	client.Get("/").AssertRedirect("/login")
	client.Post("/login", credentials(testPassword)).AssertRedirect("/")
	crossOrigin.Post("/logout", nil).AssertForbidden()
	client.Get("/").AssertOK()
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
