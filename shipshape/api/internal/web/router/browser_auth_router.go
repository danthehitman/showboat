package router

import (
	"errors"
	"log/slog"
	"net/http"

	coreerror "shipshape/internal/core/error"
	"shipshape/internal/core/iface"
	"shipshape/internal/web/dto"
	weberror "shipshape/internal/web/error"
	"shipshape/internal/web/middleware"
	"shipshape/internal/web/utils"
)

type BrowserAuthRouter struct {
	auth   iface.AuthService
	logger *slog.Logger
	origin string
}

func NewBrowserAuthRouter(auth iface.AuthService, logger *slog.Logger, origin string) *BrowserAuthRouter {
	return &BrowserAuthRouter{auth: auth, logger: logger, origin: origin}
}

func (router *BrowserAuthRouter) RegisterRoutes(mux *http.ServeMux) {
	register := func(pattern string, handler middleware.AppHandler) {
		mux.Handle(pattern, middleware.ErrorHandler(router.logger, middleware.BrowserGuard(router.origin, handler)))
	}
	// OTP issuance has no credential transport; reuse its generic response and
	// safe failure logging rather than inventing a second issuance behavior.
	register("POST /api/browser/otp", NewAuthRouter(router.auth, router.logger).requestOTP)
	register("POST /api/browser/session", router.createSession)
	register("GET /api/browser/me", router.me)
	register("DELETE /api/browser/session", router.logout)
}

func (router *BrowserAuthRouter) createSession(w http.ResponseWriter, r *http.Request) error {
	var req dto.SessionCreateRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return weberror.BadRequestError{Message: err.Error()}
	}
	token, expires, err := router.auth.CreateSession(r.Context(), req.Email, req.OTP)
	if err != nil {
		return err
	}
	utils.SetBrowserSession(w, token, expires)
	return utils.WriteJSON(w, http.StatusCreated, dto.BrowserSessionResponse{ExpiresAt: expires})
}

func (router *BrowserAuthRouter) me(w http.ResponseWriter, r *http.Request) error {
	principal, err := router.auth.Authenticate(r.Context(), utils.BrowserToken(r))
	if err != nil {
		if errors.Is(err, coreerror.ErrUnauthorized) {
			utils.ClearBrowserSession(w)
		}
		return err
	}
	return utils.WriteJSON(w, http.StatusOK, dto.IdentityResponse{Email: principal.Email})
}

func (router *BrowserAuthRouter) logout(w http.ResponseWriter, r *http.Request) error {
	token := utils.BrowserToken(r)
	if _, err := router.auth.Authenticate(r.Context(), token); err != nil {
		if errors.Is(err, coreerror.ErrUnauthorized) {
			utils.ClearBrowserSession(w)
		}
		return err
	}
	if err := router.auth.Logout(r.Context(), token); err != nil {
		return err
	}
	utils.ClearBrowserSession(w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
