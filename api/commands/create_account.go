package commands

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type CreateAccount struct{}

func (CreateAccount) Name() string        { return "account:create" }
func (CreateAccount) Description() string { return "Create the private Looplog account" }

var errAccountExists = errors.New("the private Looplog account already exists")

func (CreateAccount) Run(ctx context.Context, c *console.Console) error {
	users := db.Table("users")
	exists, err := users.Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return errAccountExists
	}

	email, err := c.Ask(ctx, "Email address", console.Required(), console.Validate(func(address string) error {
		input := struct{ Email string }{Email: strings.ToLower(address)}
		invalid, err := validation.Validate(ctx, &input, rule.Field(&input.Email, rule.Required, rule.Email))
		if err != nil {
			return err
		}
		if len(invalid) != 0 {
			return errors.New("enter a valid email address")
		}
		return nil
	}))
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "Choose a password", console.Required(),
		console.Hint("Use at least eight characters. Spaces at the beginning and end are ignored."),
	)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return errors.New("use at least eight characters and at most 72 bytes for the password")
	}
	confirmation, err := c.Secret(ctx, "Confirm password", console.Required())
	if err != nil {
		return err
	}
	if password != confirmation {
		return errors.New("the passwords do not match")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	// Both concurrent attempts use ID 1, so only one insert can succeed.
	now := date.Now(ctx)
	count, err := users.InsertOrIgnore(ctx, db.Values{
		"id":         1,
		"email":      strings.ToLower(email),
		"password":   hashed,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return err
	}
	if count == 0 {
		return errAccountExists
	}

	c.Info("Looplog account created.")
	return nil
}
