package handler

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"

	"github.com/xinlonghe2512/codec-lens/internal/server"
	validator "github.com/xinlonghe2512/codec-lens/internal/validator"
)

// Handler provides base functionality for all handlers
type Handler struct {
	server *server.Server
}

// NewHandler creates a new base handler
func NewHandler(s *server.Server) Handler {
	return Handler{server: s}
}

// HandlerFunc represents a typed handler function that processes a request
// and returns a response.
type HandlerFunc[Req validator.Validatable, Res any] func(
	w http.ResponseWriter,
	r *http.Request,
	req Req,
) (Res, error)

// HandlerFuncNoContent represents a typed handler function that processes
// a request without returning content.
type HandlerFuncNoContent[Req validator.Validatable] func(
	w http.ResponseWriter,
	r *http.Request,
	req Req,
) error

// ResponseHandler handles different response types.
type ResponseHandler interface {
	Handle(w http.ResponseWriter, result interface{}) error
}

// JSONResponseHandler writes a JSON response.
type JSONResponseHandler struct {
	status int
}

func (h JSONResponseHandler) Handle(
	w http.ResponseWriter,
	result interface{},
) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(h.status)

	return json.NewEncoder(w).Encode(result)
}

// NoContentResponseHandler writes a response without a body.
type NoContentResponseHandler struct {
	status int
}

func (h NoContentResponseHandler) Handle(
	w http.ResponseWriter,
	_ interface{},
) error {
	w.WriteHeader(h.status)
	return nil
}

// FileResponseHandler writes a file response.
type FileResponseHandler struct {
	status      int
	filename    string
	contentType string
}

func (h FileResponseHandler) Handle(
	w http.ResponseWriter,
	result interface{},
) error {
	data, ok := result.([]byte)
	if !ok {
		return fmt.Errorf("invalid file response type: expected []byte")
	}

	disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": h.filename,
	})
	if disposition == "" {
		return fmt.Errorf("invalid attachment filename")
	}

	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Type", h.contentType)
	w.WriteHeader(h.status)

	_, err := w.Write(data)
	return err
}

// handleRequest executes the request lifecycle:
// bind and validate, execute handler, and write response.
func handleRequest[Req validator.Validatable](
	w http.ResponseWriter,
	r *http.Request,
	req Req,
	handler func(
		w http.ResponseWriter,
		r *http.Request,
		req Req,
	) (interface{}, error),
	responseHandler ResponseHandler,
) error {
	if err := validator.BindAndValidate(r, req); err != nil {
		return err
	}

	result, err := handler(w, r, req)
	if err != nil {
		return err
	}

	return responseHandler.Handle(w, result)
}

// Handle wraps a typed handler with request validation and JSON response handling.
func Handle[Req validator.Validatable, Res any](
	handler HandlerFunc[Req, Res],
	status int,
	req Req,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handleRequest(
			w,
			r,
			req,
			func(
				w http.ResponseWriter,
				r *http.Request,
				req Req,
			) (interface{}, error) {
				return handler(w, r, req)
			},
			JSONResponseHandler{status: status},
		)

		if err != nil {
			writeError(w, err)
		}
	}
}

// HandleFile wraps a typed handler with request validation and file response handling.
func HandleFile[Req validator.Validatable](
	handler HandlerFunc[Req, []byte],
	status int,
	req Req,
	filename string,
	contentType string,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handleRequest(
			w,
			r,
			req,
			func(
				w http.ResponseWriter,
				r *http.Request,
				req Req,
			) (interface{}, error) {
				return handler(w, r, req)
			},
			FileResponseHandler{
				status:      status,
				filename:    filename,
				contentType: contentType,
			},
		)

		if err != nil {
			writeError(w, err)
		}
	}
}

// HandleNoContent wraps a typed handler with request validation
// and no-content response handling.
func HandleNoContent[Req validator.Validatable](
	handler HandlerFuncNoContent[Req],
	status int,
	req Req,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handleRequest(
			w,
			r,
			req,
			func(
				w http.ResponseWriter,
				r *http.Request,
				req Req,
			) (interface{}, error) {
				return nil, handler(w, r, req)
			},
			NoContentResponseHandler{status: status},
		)

		if err != nil {
			writeError(w, err)
		}
	}
}

// writeError writes a generic internal server error.
// Replace this with your centralized application error handler
// when your error types and status mapping are available.
func writeError(w http.ResponseWriter, err error) {
	http.Error(
		w,
		http.StatusText(http.StatusInternalServerError),
		http.StatusInternalServerError,
	)
}
