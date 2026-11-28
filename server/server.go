package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/session"
)

// maxBodyBytes caps request bodies: the largest legitimate one is a single armored Toc.
const maxBodyBytes = 64 << 10

type Server struct {
	oracle *session.Oracle
}

var _ api.StrictServerInterface = (*Server)(nil)

func New(oracle *session.Oracle) *Server {
	return &Server{
		oracle: oracle,
	}
}

// Handler serves the farMFA API, validating requests against the OpenAPI spec.
func Handler(oracle *session.Oracle) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("error loading OpenAPI spec: %w", err)
	}

	validator := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		DoNotValidateServers: true,
		ErrorHandler: func(w http.ResponseWriter, message string, statusCode int) {
			writeError(w, statusCode, api.InvalidRequest, message)
		},
	})

	strict := api.NewStrictHandlerWithOptions(New(oracle), nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeError(w, http.StatusBadRequest, api.InvalidRequest, err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "failed to write response", "path", r.URL.Path, "err", err)
			writeError(w, http.StatusInternalServerError, api.Internal, "internal error")
		},
	})

	return guard(validator(api.Handler(strict))), nil
}

// guard caps request bodies and turns panics into a 500, so one bad request can't take the server down.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				slog.ErrorContext(r.Context(), "panic serving request", "path", r.URL.Path, "panic", v)
				writeError(w, http.StatusInternalServerError, api.Internal, "internal error")
			}
		}()
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code api.ErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(api.Error{Code: code, Message: message})
}
