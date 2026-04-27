package endpoints

import (
	"encoding/json"
	"net/http"

	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
	timeresolver "wolt.com/restaurant/opening-hours/service/restaurant-time-service/internal/time-resolver"
)

func (s *Server) PostApiV1ResolveOpeningTime(w http.ResponseWriter, r *http.Request) {
	s.Logger.Infof("Request with path %s", r.URL.Path)
	var openTimeData api.RestaurantTimeOpeningRequest
	if err := json.NewDecoder(r.Body).Decode(&openTimeData); err != nil {
		s.Logger.Errorf("Failed to decode request body: %s", err)
		s.write400BadRequest(w, err, "failed to decode request body")
		return
	}
	s.Logger.Debugf("Received payload %+v\n", openTimeData)
	text, err := timeresolver.InterpreteOpeningHours(openTimeData)
	if err != nil {
		s.write400BadRequest(w, err, "failed to resolve input")
		s.Logger.Errorf("Error in processing payload: %s", err)
		return
	}
	s.write200OkWithText(w, text)
}
