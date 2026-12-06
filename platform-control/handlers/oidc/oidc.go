package oidc

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/identity"
	"app/services"
)

type callback struct {
	Code  string `json:"code"`
	State string `json:"state"`
	Error string `json:"error"`
}

func Create(r *web.Request) *web.Response {
	provider, ok := services.From(r).Identity.(*identity.OIDC)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	flow, err := provider.Begin()
	if err != nil {
		return failed(r, err)
	}

	r.Session().Put("oidc.flow", flow)

	return web.Redirect(flow.URL)
}

func Show(r *web.Request) *web.Response {
	provider, ok := services.From(r).Identity.(*identity.OIDC)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Query[callback]()
	if err != nil {
		return failed(r, err)
	}
	if form.Error != "" {
		return failed(r, errors.New("Sign-in was cancelled."))
	}

	flow, ok := r.Session().Pull[identity.Flow]("oidc.flow")
	if !ok {
		return failed(r, errors.New("Your sign-in session expired. Please try again."))
	}

	principal, err := provider.Complete(r, flow, form.Code, form.State)
	if err != nil {
		return failed(r, err)
	}

	if _, err := identity.SignIn(r, principal); err != nil {
		return failed(r, err)
	}

	return auth.RedirectIntended("/")
}

func failed(r *web.Request, err error) *web.Response {
	return web.Redirect("/login").With("error", err.Error())
}
