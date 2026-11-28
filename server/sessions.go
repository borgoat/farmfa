package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/session"
	"github.com/labstack/echo/v4"
)

// errorResponse maps the oracle's errors to HTTP statuses; anything unexpected is logged and hidden.
func errorResponse(ctx echo.Context, err error) error {
	status, code := http.StatusInternalServerError, api.Internal
	switch {
	case errors.Is(err, session.ErrSessionNotFound):
		status, code = http.StatusNotFound, api.SessionNotFound
	case errors.Is(err, session.ErrSessionExpired):
		status, code = http.StatusGone, api.SessionExpired
	case errors.Is(err, session.ErrTocAlreadyExists):
		status, code = http.StatusConflict, api.TocAlreadyExists
	case errors.Is(err, session.ErrNotEnoughTocs):
		status, code = http.StatusConflict, api.NotEnoughTocs
	case errors.Is(err, session.ErrEmptyToc), errors.Is(err, session.ErrTocIsNotEncrypted):
		status, code = http.StatusBadRequest, api.InvalidToc
	case errors.Is(err, session.ErrInvalidKek):
		status, code = http.StatusForbidden, api.InvalidKek
	}

	msg := err.Error()
	if status == http.StatusInternalServerError {
		slog.ErrorContext(ctx.Request().Context(), "request failed", "path", ctx.Path(), "err", err)
		msg = "internal error"
	}
	return ctx.JSON(status, api.Error{Code: code, Message: msg})
}

func badRequest(ctx echo.Context) error {
	return ctx.JSON(http.StatusBadRequest, api.Error{Code: api.InvalidRequest, Message: "failed to parse request"})
}

func (s *Server) CreateSession(ctx echo.Context) error {
	var req api.CreateSessionJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return badRequest(ctx)
	}

	resp, err := s.oracle.CreateSession(ctx.Request().Context(), &req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.JSON(http.StatusOK, resp)
}

func (s *Server) GetSession(ctx echo.Context, id string) error {
	resp, err := s.oracle.GetSession(ctx.Request().Context(), id)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.JSON(http.StatusOK, resp)
}

func (s *Server) PostToc(ctx echo.Context, id string) error {
	var req api.PostTocJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return badRequest(ctx)
	}

	if err := s.oracle.AddToc(ctx.Request().Context(), id, req.EncryptedToc); err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.NoContent(http.StatusOK)
}

func (s *Server) GenerateTotp(ctx echo.Context, id string) error {
	var req api.GenerateTotpJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return badRequest(ctx)
	}

	kek := api.SessionKeyEncryptionKey(req)
	resp, err := s.oracle.GenerateTOTP(ctx.Request().Context(), id, &kek)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.JSON(http.StatusOK, resp)
}
