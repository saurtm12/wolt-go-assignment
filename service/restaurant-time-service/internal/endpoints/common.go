package endpoints

import (
	"encoding/json"
	"net/http"

	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
)

type Server struct {
	Logger logging.Logger
}

func (s *Server) GetApiDocs(w http.ResponseWriter, r *http.Request) {
	swagger, err := api.GetSwagger()
	if err != nil {
		s.Logger.Errorf("Cannot get Swagger: %v", err)
		s.write500InternalError(w, err, "can not get swagger")
		return
	}
	swaggerJSON, err := swagger.MarshalJSON()
	if err != nil {
		s.Logger.Errorf("failed to marshall swagger: %v", err)
		s.write500InternalError(w, err, "failed to marshall swagger")
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(swaggerJSON)
	if err != nil {
		s.Logger.Errorf("failed to write swagger to response: %s", err)
	}
}
func (s *Server) GetStatus(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (s *Server) write400BadRequest(w http.ResponseWriter, err error, message string) {
	errMessage := err.Error()
	errorResponse := api.ErrorResponse{
		Error:   &errMessage,
		Message: &message,
	}
	responseBody, err1 := json.Marshal(errorResponse)
	if err1 != nil {
		http.Error(w, "Failed to response with the an error", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, err = w.Write(responseBody)
	if err != nil {
		s.Logger.Errorf("Can not write response body: %v", err)
	}
}

func (s *Server) write500InternalError(w http.ResponseWriter, err error, message string) {
	errMessage := err.Error()
	errorResponse := api.ErrorResponse{
		Error:   &errMessage,
		Message: &message,
	}
	responseBody, err1 := json.Marshal(errorResponse)
	if err1 != nil {
		http.Error(w, "Failed to response with the an error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_, err = w.Write(responseBody)
	if err != nil {
		s.Logger.Errorf("Can not write response body: %v", err)
	}
}

func (s *Server) write200OkWithText(w http.ResponseWriter, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(text))
	if err != nil {
		s.Logger.Errorf("Can not write response body: %v", err)
	}
}
