package api

import (
	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"net/http"
)

func (s *server) diagnoseCommands(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusGone, map[string]string{"message": "命令诊断必须从服务器详情进入"})
}

func (s *server) diagnoseServerCommands(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Event *types.Event `json:"event"`
	}
	if !decode(w, r, &request) {
		return
	}
	if request.Event == nil {
		writeStoreError(w, &application.ValidationError{Message: "请提供 event 模拟事件"})
		return
	}
	result, err := application.NewCommands(s.store, nil, s.logger).DiagnoseForServer(r.Context(), r.PathValue("serverId"), *request.Event)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *server) simulateCommandDraft(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusGone, map[string]string{"message": "命令模拟必须从服务器详情进入"})
}

func (s *server) simulateServerCommandDraft(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID      string       `json:"id"`
		Detail  *string      `json:"detail"`
		Enabled *bool        `json:"enabled"`
		Event   *types.Event `json:"event"`
	}
	if !decode(w, r, &request) {
		return
	}
	bad := func(message string) { writeStoreError(w, &application.ValidationError{Message: message}) }
	if request.Event == nil {
		bad("请提供 event 模拟事件")
		return
	}
	service := application.NewCommands(s.store, nil, s.logger)
	var result application.CommandDecision
	var err error
	if request.ID != "" {
		if request.Detail != nil || request.Enabled != nil {
			bad("模拟已保存命令时不能同时覆盖草稿配置")
			return
		}
		result, err = service.SimulateForServer(r.Context(), r.PathValue("serverId"), request.ID, *request.Event)
	} else {
		if request.Detail == nil || request.Enabled == nil {
			bad("模拟草稿必须提供 detail 和 enabled")
			return
		}
		result, err = service.SimulateDraftForServer(r.Context(), r.PathValue("serverId"), application.Record{Kind: "commands", ServerID: r.PathValue("serverId"), Detail: *request.Detail, Enabled: *request.Enabled}, *request.Event)
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"simulated": true, "executed": false, "result": result})
}

func (s *server) validateCommand(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusGone, map[string]string{"message": "命令校验必须从服务器详情进入"})
}

func (s *server) validateServerCommand(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Detail string `json:"detail"`
	}
	if !decode(w, r, &request) {
		return
	}
	if err := s.recordService.ValidateServerCommand(r.Context(), r.PathValue("serverId"), request.Detail); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"valid": true, "persisted": false})
}
