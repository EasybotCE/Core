package api

import (
	"context"
	"errors"
	"net/http"

	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"easybot/internal/bridge"
	"easybot/internal/model"
)

func (s *server) withServerScope(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.store.Get(r.Context(), "servers", r.PathValue("serverId")); err != nil {
			writeStoreError(w, err)
			return
		}
		next(w, r)
	}
}

type serverView struct {
	model.Record
	Bridge     bridge.Status `json:"bridge"`
	GroupCount int           `json:"groupCount"`
}

func (s *server) viewServer(ctx context.Context, item model.Record) (serverView, error) {
	// 详情与列表不回显令牌；需要令牌时使用 GET /api/v1/servers/{serverId}/token。
	detail, err := application.RedactServerToken(item.Detail)
	if err != nil {
		return serverView{}, &application.ValidationError{Message: "server config must be valid JSON"}
	}
	item.Detail = detail
	view := serverView{Record: item, Bridge: bridge.Status{ServerID: item.ID, ServerName: item.Name, State: "unavailable"}}
	storage, err := s.scoped()
	if err != nil {
		return view, err
	}
	groups, err := storage.ServerGroupDirectory(ctx, item.ID)
	if err != nil {
		return view, err
	}
	for _, group := range groups {
		if group.Linked {
			view.GroupCount++
		}
	}
	if s.serverService.Available() {
		status, err := s.serverService.Status(item.ID)
		if err != nil {
			return view, err
		}
		view.Bridge = status
	}
	return view, nil
}

func (s *server) listServers(w http.ResponseWriter, r *http.Request) {
	items, err := s.recordService.List(r.Context(), "servers")
	if err != nil {
		writeStoreError(w, err)
		return
	}
	views := make([]serverView, 0, len(items))
	for _, item := range items {
		view, err := s.viewServer(r.Context(), item)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		views = append(views, view)
	}
	writeJSON(w, http.StatusOK, views)
}

func (s *server) getServer(w http.ResponseWriter, r *http.Request) {
	item, err := s.store.Get(r.Context(), "servers", r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	view, err := s.viewServer(r.Context(), item)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *server) updateServer(w http.ResponseWriter, r *http.Request) {
	var item application.Record
	if !decode(w, r, &item) {
		return
	}
	item.Kind, item.ID, item.ServerID = "servers", r.PathValue("serverId"), ""
	saved, err := s.recordService.Update(r.Context(), item)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *server) serverRecords(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if kind != "commands" && kind != "command-identities" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "服务器详情仅支持命令和命令身份记录"})
		return
	}
	items, err := s.store.ListScoped(r.Context(), kind, r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) getServerCommand(w http.ResponseWriter, r *http.Request) {
	s.getServerRecordByKind(w, r, "commands")
}
func (s *server) getServerRecord(w http.ResponseWriter, r *http.Request) {
	s.getServerRecordByKind(w, r, r.PathValue("kind"))
}
func (s *server) getServerRecordByKind(w http.ResponseWriter, r *http.Request, kind string) {
	if kind != "commands" && kind != "command-identities" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "服务器详情仅支持命令和命令身份记录"})
		return
	}
	item, err := s.store.Get(r.Context(), kind, r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if item.ServerID != r.PathValue("serverId") {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "记录不存在"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

type scopedStore interface {
	ServerForConversation(context.Context, string, string, string) (string, error)
	SetServerPrivateAccount(context.Context, string, string, string, bool) error
	ListScoped(context.Context, string, string) ([]model.Record, error)
	ServerGroupDirectory(context.Context, string) ([]model.ServerSocialGroup, error)
	SetServerSocialGroup(context.Context, string, model.ServerSocialGroup) error
	CommandAuditsForServer(context.Context, string) ([]model.CommandAudit, error)
	BindingAuditForServer(context.Context, string, int) ([]map[string]any, error)
	ListBindingsForServer(context.Context, string) ([]model.Binding, error)
	ServerBindingSettings(context.Context, string) (int, error)
	SetServerBindingSettings(context.Context, string, int) (int, error)
}

func (s *server) scoped() (scopedStore, error) {
	store, ok := any(s.store).(scopedStore)
	if !ok {
		return nil, errors.New("server scoped storage unavailable")
	}
	return store, nil
}

func (s *server) setServerPrivateAccount(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if !decode(w, r, &body) {
		return
	}
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err = storage.SetServerPrivateAccount(r.Context(), r.PathValue("serverId"), r.PathValue("adapterId"), r.PathValue("accountId"), body.Enabled); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": body.Enabled})
}

func (s *server) serverGroups(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	groups, err := storage.ServerGroupDirectory(r.Context(), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

func (s *server) saveServerGroup(w http.ResponseWriter, r *http.Request) {
	var group model.ServerSocialGroup
	if !decode(w, r, &group) {
		return
	}
	group.AdapterID, group.PeerType, group.PeerID = r.PathValue("adapterId"), r.PathValue("peerType"), r.PathValue("peerId")
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err = storage.SetServerSocialGroup(r.Context(), r.PathValue("serverId"), group); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, group)
}

func (s *server) serverCommands(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	items, err := storage.ListScoped(r.Context(), "commands", r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) saveServerCommand(w http.ResponseWriter, r *http.Request, update bool) {
	s.saveServerRecord(w, r, update, "commands")
}

func (s *server) createServerRecord(w http.ResponseWriter, r *http.Request) {
	s.saveServerRecord(w, r, false, r.PathValue("kind"))
}
func (s *server) updateServerRecord(w http.ResponseWriter, r *http.Request) {
	s.saveServerRecord(w, r, true, r.PathValue("kind"))
}

func (s *server) saveServerRecord(w http.ResponseWriter, r *http.Request, update bool, kind string) {
	serverID := r.PathValue("serverId")
	if kind != "commands" && kind != "command-identities" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "服务器详情仅支持命令和命令身份记录"})
		return
	}
	var item application.Record
	if !decode(w, r, &item) {
		return
	}
	item.Kind, item.ServerID = kind, serverID
	if update {
		item.ID = r.PathValue("id")
	}
	var saved application.Record
	var err error
	if update {
		saved, err = s.recordService.Update(r.Context(), item)
	} else {
		saved, err = s.recordService.Create(r.Context(), item)
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	status := http.StatusOK
	if !update {
		status = http.StatusCreated
	}
	writeJSON(w, status, saved)
}

func (s *server) createServerCommand(w http.ResponseWriter, r *http.Request) {
	s.saveServerCommand(w, r, false)
}
func (s *server) updateServerCommand(w http.ResponseWriter, r *http.Request) {
	s.saveServerCommand(w, r, true)
}

func (s *server) deleteServerCommand(w http.ResponseWriter, r *http.Request) {
	s.deleteServerRecordByKind(w, r, "commands")
}
func (s *server) deleteServerRecord(w http.ResponseWriter, r *http.Request) {
	s.deleteServerRecordByKind(w, r, r.PathValue("kind"))
}
func (s *server) deleteServerRecordByKind(w http.ResponseWriter, r *http.Request, kind string) {
	if kind != "commands" && kind != "command-identities" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "服务器详情仅支持命令和命令身份记录"})
		return
	}
	serverID, id := r.PathValue("serverId"), r.PathValue("id")
	item, err := s.store.Get(r.Context(), kind, id)
	if err != nil || item.ServerID != serverID {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "命令不存在"})
		return
	}
	if err = s.recordService.Delete(r.Context(), kind, id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) simulateServerCommand(w http.ResponseWriter, r *http.Request) {
	var event types.Event
	if !decode(w, r, &event) {
		return
	}
	event.ServerID = r.PathValue("serverId")
	result, err := s.commandService.SimulateForServer(r.Context(), r.PathValue("serverId"), r.PathValue("id"), event)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *server) serverCommandAudit(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	items, err := storage.CommandAuditsForServer(r.Context(), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) listServerBindings(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	items, err := storage.ListBindingsForServer(r.Context(), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) serverBindingAudit(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	items, err := storage.BindingAuditForServer(r.Context(), r.PathValue("serverId"), 50)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) serverBindingSettings(w http.ResponseWriter, r *http.Request) {
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	limit, err := storage.ServerBindingSettings(r.Context(), r.PathValue("serverId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"maxPlayersPerAccount": limit, "minPlayersPerAccount": model.MinPlayersPerAccount, "maxPlayersLimit": model.MaxPlayersPerAccount})
}
func (s *server) updateServerBindingSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		MaxPlayersPerAccount int `json:"maxPlayersPerAccount"`
	}
	if !decode(w, r, &body) {
		return
	}
	storage, err := s.scoped()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	limit, err := storage.SetServerBindingSettings(r.Context(), r.PathValue("serverId"), body.MaxPlayersPerAccount)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"maxPlayersPerAccount": limit, "minPlayersPerAccount": model.MinPlayersPerAccount, "maxPlayersLimit": model.MaxPlayersPerAccount})
}
