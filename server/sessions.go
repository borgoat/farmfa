package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/session"
)

// errorResponse maps the oracle's errors to HTTP statuses; anything unexpected is logged and hidden.
func errorResponse(ctx context.Context, err error) (int, api.Error) {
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
	case errors.Is(err, session.ErrEmptyToc), errors.Is(err, session.ErrTocIsNotEncrypted), errors.Is(err, session.ErrInvalidTocSignature):
		status, code = http.StatusBadRequest, api.InvalidToc
	case errors.Is(err, session.ErrInvalidKek):
		status, code = http.StatusForbidden, api.InvalidKek
	}

	msg := err.Error()
	if status == http.StatusInternalServerError {
		slog.ErrorContext(ctx, "request failed", "err", err)
		msg = "internal error"
	}
	return status, api.Error{Code: code, Message: msg}
}

func (s *Server) CreateSession(ctx context.Context, req api.CreateSessionRequestObject) (api.CreateSessionResponseObject, error) {
	resp, err := s.oracle.CreateSession(ctx, req.Body)
	if err != nil {
		status, body := errorResponse(ctx, err)
		return api.CreateSessiondefaultJSONResponse{StatusCode: status, Body: body}, nil
	}

	return api.CreateSession200JSONResponse(*resp), nil
}

func (s *Server) GetSession(ctx context.Context, req api.GetSessionRequestObject) (api.GetSessionResponseObject, error) {
	resp, err := s.oracle.GetSession(ctx, req.Id)
	if err != nil {
		status, body := errorResponse(ctx, err)
		return api.GetSessiondefaultJSONResponse{StatusCode: status, Body: body}, nil
	}

	return api.GetSession200JSONResponse(*resp), nil
}

func (s *Server) PostToc(ctx context.Context, req api.PostTocRequestObject) (api.PostTocResponseObject, error) {
	if err := s.oracle.AddToc(ctx, req.Id, req.Body.EncryptedToc); err != nil {
		status, body := errorResponse(ctx, err)
		return api.PostTocdefaultJSONResponse{StatusCode: status, Body: body}, nil
	}

	return api.PostToc200Response{}, nil
}

func (s *Server) GenerateTotp(ctx context.Context, req api.GenerateTotpRequestObject) (api.GenerateTotpResponseObject, error) {
	resp, err := s.oracle.GenerateTOTP(ctx, req.Id, req.Body)
	if err != nil {
		status, body := errorResponse(ctx, err)
		return api.GenerateTotpdefaultJSONResponse{StatusCode: status, Body: body}, nil
	}

	return api.GenerateTotp200JSONResponse(*resp), nil
}
