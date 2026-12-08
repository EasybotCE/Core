package api

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"easybot/internal/plugin"
	"easybot/internal/rendering"
	"easybot/internal/template"
)

func (s *server) registerExtensionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/templates", s.listTemplates)
	mux.HandleFunc("POST /api/v1/templates/import", s.importTemplate)
	mux.HandleFunc("GET /api/v1/templates/runtime", s.templateRuntime)
	mux.HandleFunc("GET /api/v1/templates/{templateId}", s.getTemplate)
	mux.HandleFunc("DELETE /api/v1/templates/{templateId}", s.deleteTemplate)
	mux.HandleFunc("POST /api/v1/templates/{templateId}/reload", s.reloadTemplate)
	mux.HandleFunc("POST /api/v1/templates/{templateId}/items/{itemKey}/preview", s.previewTemplate)
	mux.HandleFunc("GET /api/v1/plugins", s.listPlugins)
	mux.HandleFunc("POST /api/v1/plugins/import", s.importPlugin)
	mux.HandleFunc("GET /api/v1/plugins/{pluginId}", s.getPlugin)
	mux.HandleFunc("DELETE /api/v1/plugins/{pluginId}", s.deletePlugin)
	mux.HandleFunc("POST /api/v1/plugins/{pluginId}/enable", s.enablePlugin)
	mux.HandleFunc("POST /api/v1/plugins/{pluginId}/disable", s.disablePlugin)
	mux.HandleFunc("POST /api/v1/plugins/{pluginId}/reload", s.reloadPlugin)
	serverRoute := func(pattern string, handler http.HandlerFunc) { mux.HandleFunc(pattern, s.withServerScope(handler)) }
	serverRoute("GET /api/v1/servers/{serverId}/templates", s.serverTemplates)
	serverRoute("PUT /api/v1/servers/{serverId}/templates/{templateId}", s.saveServerTemplate)
	serverRoute("DELETE /api/v1/servers/{serverId}/templates/{templateId}", s.deleteServerTemplate)
}

func (s *server) listTemplates(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	items, err := s.templates.List(r.Context())
	if err != nil {
		managerError(w, err)
		return
	}
	out := make([]ManagedResource, 0, len(items))
	for _, v := range items {
		out = append(out, templateView(v))
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *server) getTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	v, err := s.templates.Get(r.Context(), r.PathValue("templateId"))
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, templateView(v))
}
func templateView(v template.Installed) ManagedResource {
	return ManagedResource{ID: v.Manifest.ID, Name: v.Manifest.Name, Version: v.Manifest.Version, Author: v.Manifest.Author, Description: v.Manifest.Description, Status: "installed"}
}
func (s *server) importTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "ZIP file is required and must be at most 64 MiB"})
		return
	}
	f, h, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "ZIP file is required"})
		return
	}
	defer f.Close()
	if !strings.EqualFold(filepath.Ext(h.Filename), ".zip") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "only ZIP template imports are supported"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, (64<<20)+1))
	if err != nil || len(data) > 64<<20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "ZIP exceeds size limit"})
		return
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid ZIP archive"})
		return
	}
	if len(z.File) > template.MaxFiles {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "too many ZIP entries"})
		return
	}
	v, err := s.templates.InstallZIP(r.Context(), bytes.NewReader(data), int64(len(data)))
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, templateView(v))
}
func (s *server) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	if err := s.templates.Delete(r.Context(), r.PathValue("templateId")); err != nil {
		managerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (s *server) reloadTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	v, err := s.templates.Reload(r.Context(), r.PathValue("templateId"))
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, templateView(v))
}
func (s *server) templateRuntime(w http.ResponseWriter, r *http.Request) {
	if s.renderer == nil {
		writeJSON(w, http.StatusOK, rendering.RuntimeStatus{Available: false, Error: "Chromium renderer is unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, s.renderer.Probe(r.Context()))
}
func (s *server) previewTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil || s.renderer == nil {
		managerUnavailable(w, "template renderer")
		return
	}
	var body struct {
		Context  rendering.RenderContext `json:"context"`
		ServerID string                  `json:"serverId"`
	}
	if !decode(w, r, &body) {
		return
	}
	serverID := r.PathValue("serverId")
	if serverID != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "preview route does not accept path server identity"})
		return
	}
	serverID = body.Context.ServerID
	if body.ServerID != "" && body.ServerID != serverID {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "server identity mismatch"})
		return
	}
	result, err := s.templates.Render(r.Context(), s.renderer, serverID, r.PathValue("templateId"), r.PathValue("itemKey"), body.Context)
	if err != nil {
		managerError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(result.PNG)
}
func (s *server) serverTemplates(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	items, err := s.templates.ListBindings(r.Context(), r.PathValue("serverId"))
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) saveServerTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	var body template.Binding
	if !decode(w, r, &body) {
		return
	}
	body.ServerID = r.PathValue("serverId")
	body.TemplateID = r.PathValue("templateId")
	v, err := s.templates.SetBinding(r.Context(), body)
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
func (s *server) deleteServerTemplate(w http.ResponseWriter, r *http.Request) {
	if s.templates == nil {
		managerUnavailable(w, "template manager")
		return
	}
	if err := s.templates.RemoveBinding(r.Context(), r.PathValue("serverId"), r.PathValue("templateId")); err != nil {
		managerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (s *server) listPlugins(w http.ResponseWriter, r *http.Request) {
	if s.plugins == nil {
		managerUnavailable(w, "plugin manager")
		return
	}
	items, err := s.plugins.List(r.Context())
	if err != nil {
		managerError(w, err)
		return
	}
	out := make([]ManagedResource, 0, len(items))
	for _, v := range items {
		out = append(out, pluginView(v))
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *server) getPlugin(w http.ResponseWriter, r *http.Request) {
	if s.plugins == nil {
		managerUnavailable(w, "plugin manager")
		return
	}
	v, err := s.plugins.Get(r.Context(), r.PathValue("pluginId"))
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pluginView(v))
}
func pluginView(v plugin.Installation) ManagedResource {
	return ManagedResource{ID: v.Manifest.ID, Name: v.Manifest.Name, Version: v.Manifest.Version, Author: v.Manifest.Author, Description: v.Manifest.Description, Status: string(v.Status), Enabled: v.Status == plugin.StatusEnabled}
}
func (s *server) enablePlugin(w http.ResponseWriter, r *http.Request) { s.pluginAction(w, r, "enable") }
func (s *server) disablePlugin(w http.ResponseWriter, r *http.Request) {
	s.pluginAction(w, r, "disable")
}
func (s *server) reloadPlugin(w http.ResponseWriter, r *http.Request) { s.pluginAction(w, r, "reload") }
func (s *server) pluginAction(w http.ResponseWriter, r *http.Request, action string) {
	if s.plugins == nil {
		managerUnavailable(w, "plugin manager")
		return
	}
	id := r.PathValue("pluginId")
	var err error
	switch action {
	case "enable":
		err = s.plugins.Enable(r.Context(), id)
	case "disable":
		err = s.plugins.Disable(r.Context(), id)
	case "reload":
		err = s.plugins.Reload(r.Context(), id)
	}
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "action": action, "accepted": true})
}
func (s *server) importPlugin(w http.ResponseWriter, r *http.Request) {
	if s.plugins == nil {
		managerUnavailable(w, "plugin manager")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<20)
	if err := r.ParseMultipartForm(128 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "plugin file is required"})
		return
	}
	f, h, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "plugin file is required"})
		return
	}
	defer f.Close()
	kind := plugin.SourceFile
	if strings.EqualFold(filepath.Ext(h.Filename), ".zip") {
		kind = plugin.SourceZip
	}
	v, err := s.plugins.Install(r.Context(), plugin.Source{Reader: f, Name: h.Filename, Kind: kind})
	if err != nil {
		managerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, pluginView(v))
}
func (s *server) deletePlugin(w http.ResponseWriter, r *http.Request) {
	if s.plugins == nil {
		managerUnavailable(w, "plugin manager")
		return
	}
	if err := s.plugins.Remove(r.Context(), r.PathValue("pluginId")); err != nil {
		managerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func managerUnavailable(w http.ResponseWriter, name string) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"code": "manager_unavailable", "message": name + " is not connected"})
}
func managerError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, os.ErrNotExist) {
		writeJSON(w, http.StatusNotFound, map[string]string{"code": "not_found", "message": "resource not found"})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"code": "manager_error", "message": err.Error()})
}
