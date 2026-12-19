package api

import "net/http"

func (s *server) browserDownload(w http.ResponseWriter, r *http.Request) {
	d := s.managers.Download
	if d == nil {
		managerUnavailable(w, "browser download")
		return
	}
	switch r.Method {
	case http.MethodPost:
		if err := d.Start(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"message": err.Error()})
			return
		}
	case http.MethodDelete:
		d.Cancel()
	}
	writeJSON(w, http.StatusOK, d.Status())
}
