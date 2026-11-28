package api

import (
	"easybot/internal/model"
	"net/http"
)

func (s *server) socialGroups(w http.ResponseWriter, r *http.Request) {
	result, err := s.socialService.List(r.Context(), r.URL.Query().Get("adapterId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (s *server) saveSocialGroup(w http.ResponseWriter, r *http.Request) {
	var g model.SocialGroup
	if !decode(w, r, &g) {
		return
	}
	g.AdapterID = r.PathValue("id")
	g.PeerType = r.PathValue("peerType")
	g.PeerID = r.PathValue("peerId")
	result, err := s.socialService.Save(r.Context(), g)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (s *server) adapterEnabled(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.Enabled == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "enabled is required"})
		return
	}
	result, err := s.adapterService.SetEnabled(r.Context(), r.PathValue("id"), *body.Enabled)
	if err != nil {
		writeAdapterConfigError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (s *server) deleteAdapter(w http.ResponseWriter, r *http.Request) {
	if err := s.adapterService.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeAdapterConfigError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
