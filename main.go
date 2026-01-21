package main

import (
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

func main() {
	// define new text handler
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	slog.SetDefault(logger)

	r := chi.NewRouter()
	r.Use(Logger(logger))

	r.Get("/hello", wrapHandler(hello))
	r.Get("/bad", wrapHandler(badData))
	r.Get("/badapi", wrapHandler(badApi))

	srv := http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	log.Println("Listening on port 8080")
	log.Fatal(srv.ListenAndServe())
}

func badData(w http.ResponseWriter, r *http.Request) error {
	return errors.New("bad data error")
}

func badApi(w http.ResponseWriter, r *http.Request) error {
	AppendAttrs(r.Context(), slog.String("note", "bad request being made"))

	return NewFault(http.StatusBadRequest, errors.New("bad request"), errors.New("testing bad data"))
}

func hello(w http.ResponseWriter, r *http.Request) error {

	AppendAttrs(r.Context(), slog.String("msg", "hello world"))

	return respondJSON(w, http.StatusOK, "hello world")
}

// the new custom handler
type APIHandler func(w http.ResponseWriter, r *http.Request) error

// checks if there is an error and returns a response
func wrapHandler(h APIHandler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			var f Fault
			// if the type is a fault
			if ok := errors.As(err, &f); ok {
				SetError(r.Context(), f)
				respondJSON(w, f.APIError.StatusCode, f.APIError)
				return
			} else {
				SetError(r.Context(), err)
				respondJSON(w, http.StatusInternalServerError, map[string]any{
					"status_code": http.StatusInternalServerError,
					"msg":         "internal server error",
				})
				return
			}
		}

		AppendAttrs(r.Context(), slog.String("msg", "http request successful"))
	})
}

// helper for json
func respondJSON(w http.ResponseWriter, statusCode int, payload any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(payload)
}
