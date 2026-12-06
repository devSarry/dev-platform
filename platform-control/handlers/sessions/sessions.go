package sessions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/identity"
	"app/services"
)

type Login struct {
	ID string `json:"id"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ID, rule.Required))
}

func Create(r *web.Request) *web.Response {
	provider := services.From(r).Identity

	props := inertia.Props{"provider": provider.Name()}
	switch p := provider.(type) {
	case *identity.Static:
		props["identities"] = p.Users()
	case *identity.OIDC:
		props["providerLabel"] = p.Label()
	}

	return inertia.Render("auth/Login", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	static, ok := services.From(r).Identity.(*identity.Static)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	principal, ok := static.Find(form.ID)
	if !ok {
		return web.Invalid("id", "Unknown identity.")
	}

	if _, err := identity.SignIn(r, principal); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}
