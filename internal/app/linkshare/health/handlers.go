package health

import (
	"net/http"

	"github.com/7om3k/goprojects/httpserver"
)

func healthCheckHandler(w http.ResponseWriter, _ *http.Request) error {
	body := httpserver.JSONMessage{Message: "ok"}
	if err := httpserver.RespondSuccessWithJSON(w, body, http.StatusOK); err != nil {
		return err
	}
	return nil
}
