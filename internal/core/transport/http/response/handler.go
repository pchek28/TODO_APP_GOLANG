package core_http_response

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_logger "github.com/pchek28/TODO_APP-GOALNG-/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(
	log *core_logger.Logger,
	rw http.ResponseWriter,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))
	h.rw.WriteHeader(statusCode)

	response := map[string]string{
		"message": msg,
		"error":   msg,
	}

	if err := json.NewEncoder(h.rw).Encode(response); err != nil {
		h.log.Error("failed to encode panic response", zap.Error(err))
	}
}
