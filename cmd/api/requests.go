package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const jsonContentType = "application/json"

// errRequestRejected signals that decodeJSON already wrote an error response.
var errRequestRejected = errors.New("request rejected")

// decodeJSON decodes exactly one JSON value from the request body into dst.
//
// It requires an application/json Content-Type (parameters such as charset are
// allowed), rejects malformed or trailing JSON, and permits unknown fields so
// new request fields can be added without breaking older clients. On failure it
// writes the error response and returns an error; callers only need to return.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != jsonContentType {
		respondWithError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json", nil)
		return errRequestRejected
	}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return err
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("request body must contain a single JSON object")
		}
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return errRequestRejected
	}

	return nil
}
