package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"An"},
		"email":                 {"An@Example.com"},
		"password":              {"secret-pass"},
		"password_confirmation": {"secret-pass"},
	}).AssertRedirect("/orders").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "an@example.com"})
}

func TestEmailsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {"An"},
		"email":                 {existing.Email},
		"password":              {"secret-pass"},
		"password_confirmation": {"secret-pass"},
	}).AssertInvalid("email").AssertGuest()
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/orders").
		AssertAuthenticatedAs(&user)

	client.ActingAs(&user).Delete("/logout").AssertRedirect("/login").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}
