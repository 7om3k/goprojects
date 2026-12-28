/*
Author github.com/7om3k
*/

package httpserver

import (
	json "encoding/json/v2"
	"errors"
	"net/http"
)

type JSONMessage struct {
	Message string `json:"message"`
}

/*
RespondSuccessWithJSON is meant to respond json with 2xx status code.
*/
func RespondSuccessWithJSON(w http.ResponseWriter, body any, statusCode int) error {
	if body == nil {
		return errors.New("trying to respond success with empty body for json response")
	}

	if statusCode < 200 || statusCode >= 300 {
		return errors.New("error responding success with json: status code must be between 200 and 299")
	}

	if statusCode == http.StatusNoContent {
		// Go would panic when trying to respond with 204 (No Content) and not nilable body
		return errors.New("responding json with status code 204 (No Content) not allowed")
	}

	b, err := json.Marshal(body)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if _, err := w.Write(b); err != nil {
		return err
	}

	return nil
}

// RespondClientErrorWithJSON is meant to respond with 4xx status code
func RespondClientErrorWithJSON(w http.ResponseWriter, body any, statusCode int) error {
	if body == nil {
		return errors.New("trying to respond client error with empty body for json response")
	}

	if statusCode < 400 || statusCode >= 500 {
		return errors.New("error responding client error with json: status code must be between 400 and 500")
	}

	b, err := json.Marshal(body)
	if err != nil {
		return err
	}

	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if _, wErr := w.Write(b); wErr != nil {
		return wErr
	}

	return nil
}
