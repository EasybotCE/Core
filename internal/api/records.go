package api

import (
	"easybot/internal/application"
	"errors"
	"net/http"
)

func (s *server) listRecords(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind == "commands" || kind == "command-identities" {
		writeJSON(w, http.StatusGone, map[string]string{"message": "命令与身份需在服务器详情中查询"})
		return
	}
	items, err := s.recordService.List(r.Context(), r.URL.Query().Get("kind"))
	if err != nil {
		var validation *application.ValidationError
		if errors.As(err, &validation) {
			writeStoreError(w, err)
		} else {
			http.Error(w, "database query failed", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) createRecord(w http.ResponseWriter, r *http.Request) {
	var item application.Record
	if !decode(w, r, &item) {
		return
	}
	if item.Kind == "adapters" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "请使用适配器专用接口创建配置"})
		return
	}
	if item.Kind == "commands" || item.Kind == "command-identities" {
		writeJSON(w, http.StatusGone, map[string]string{"message": "命令与身份需在服务器详情中配置"})
		return
	}
	item, err := s.recordService.Create(r.Context(), item)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
func (s *server) updateRecord(w http.ResponseWriter, r *http.Request) {
	var item application.Record
	if !decode(w, r, &item) {
		return
	}
	item.ID, item.Kind = r.PathValue("id"), r.PathValue("kind")
	if item.Kind == "adapters" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "请使用适配器专用接口更新配置或自启动设置"})
		return
	}
	if item.Kind == "commands" || item.Kind == "command-identities" {
		writeJSON(w, http.StatusGone, map[string]string{"message": "命令与身份需在服务器详情中配置"})
		return
	}
	item, err := s.recordService.Update(r.Context(), item)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (s *server) deleteRecord(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("kind") == "commands" || r.PathValue("kind") == "command-identities" {
		writeJSON(w, http.StatusGone, map[string]string{"message": "命令与身份需在服务器详情中配置"})
		return
	}
	if r.PathValue("kind") == "adapters" {
		s.deleteAdapter(w, r)
		return
	}
	if err := s.recordService.Delete(r.Context(), r.PathValue("kind"), r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
