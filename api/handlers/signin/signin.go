package signin

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	// Match the console password prompt, which trims surrounding whitespace.
	r.Transform(func(field string, value any) any {
		switch text, ok := value.(string); {
		case ok && field == "password":
			return strings.TrimSpace(text)
		case ok && field == "email":
			return strings.ToLower(text)
		default:
			return value
		}
	})
	form, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Abortf(http.StatusUnprocessableEntity, "The email address or password is incorrect.")
	}

	cookie, err := issueCookie(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent().WithCookie(cookie)
}

func Destroy(r *web.Request) *web.Response {
	cookie := authCookie(r)
	cookie.MaxAge = -1
	cookie.Expires = time.Unix(1, 0)

	return web.NoContent().WithCookie(cookie)
}
