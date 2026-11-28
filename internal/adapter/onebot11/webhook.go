package onebot11

import "net/http"

func (m *Manager) Webhook(w http.ResponseWriter, r *http.Request) {
	runtime := m.get(r.PathValue("id"))
	handler, ok := runtime.(interface {
		Webhook(http.ResponseWriter, *http.Request)
	})
	if !ok {
		http.Error(w, "callback unavailable", 503)
		return
	}
	handler.Webhook(w, r)
}
