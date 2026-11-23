package router

import (
	"log/slog"
	"net/http"

	"shipshape/internal/core/iface"
	"shipshape/internal/web/dto"
	weberror "shipshape/internal/web/error"
	"shipshape/internal/web/middleware"
	"shipshape/internal/web/utils"
)

const genericOTPMessage = "If the email is authorized, a verification code has been sent."

type AuthRouter struct {
	auth   iface.AuthService
	logger *slog.Logger
}

func NewAuthRouter(auth iface.AuthService, logger *slog.Logger) *AuthRouter {
	return &AuthRouter{auth: auth, logger: logger}
}

func (router *AuthRouter) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /auth/otp", middleware.ErrorHandler(router.logger, router.requestOTP))
	mux.Handle("POST /auth/session", middleware.ErrorHandler(router.logger, router.createSession))
	// These handlers authenticate before returning identity or revoking a session.
	mux.Handle("DELETE /auth/session", middleware.ErrorHandler(router.logger, router.logout))
	mux.Handle("GET /api/me", middleware.ErrorHandler(router.logger, router.me))
}

func (router *AuthRouter) requestOTP(w http.ResponseWriter, r *http.Request) error {
	var req dto.OTPRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return weberror.BadRequestError{Message: err.Error()}
	}
	if err := router.auth.RequestOTP(r.Context(), req.Email); err != nil {
		// Preserve the generic 202 even on delivery/store failure. Correlate the
		// failure without exposing/logging the address, code, or dependency error text.
		middleware.LoggerFromContext(r.Context(), router.logger).ErrorContext(r.Context(), "OTP request failed", middleware.ErrorLogFields(err)...)
	}
	return utils.WriteJSON(w, http.StatusAccepted, dto.OTPResponse{Message: genericOTPMessage})
}

func (router *AuthRouter) createSession(w http.ResponseWriter, r *http.Request) error {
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
	return utils.WriteJSON(w, http.StatusCreated, dto.SessionResponse{Token: token, TokenType: "Bearer", ExpiresAt: expires})
}

func (router *AuthRouter) me(w http.ResponseWriter, r *http.Request) error {
	principal, err := router.auth.Authenticate(r.Context(), utils.BearerToken(r))
	if err != nil {
		return err
	}
	// Identity is not a grant of GitHub permissions or administrator rights.
	return utils.WriteJSON(w, http.StatusOK, dto.IdentityResponse{Email: principal.Email})
}

func (router *AuthRouter) logout(w http.ResponseWriter, r *http.Request) error {
	token := utils.BearerToken(r)
	if _, err := router.auth.Authenticate(r.Context(), token); err != nil {
		return err
	}
	if err := router.auth.Logout(r.Context(), token); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
