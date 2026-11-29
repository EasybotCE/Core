package api

import (
	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"net/http"
)

func (s *server) simulateCommand(w http.ResponseWriter, r *http.Request) {
	var e types.Event
	if !decode(w, r, &e) {
		return
	}
	service := application.NewCommands(s.store, nil, s.logger)
	result, err := service.Simulate(r.Context(), r.PathValue("id"), e)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, 200, result)
}
func (s *server) commandAudit(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.CommandAudits(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, 200, items)
}
