package api

import "net/http"

func (s *server) registerRoutes(mux *http.ServeMux) {
	s.registerSystemRoutes(mux)
	s.registerAuthRoutes(mux)
	s.registerRecordRoutes(mux)
	s.registerCommandDiagnosticRoutes(mux)
	s.registerAdapterRoutes(mux)
	s.registerLogRoutes(mux)
	s.registerBridgeRoutes(mux)
	s.registerBindingRoutes(mux)
}

func (s *server) registerSystemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/app/info", s.info)
	mux.HandleFunc("GET /api/v1/dashboard/data", s.dashboard)
}

func (s *server) registerAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/setup/status", s.setupStatus)
	mux.HandleFunc("GET /api/v1/auth/session", s.authSession)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
}

func (s *server) registerRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/commands/{id}/simulate", s.simulateCommand)
	mux.HandleFunc("GET /api/v1/commands/audit", s.commandAudit)
	mux.HandleFunc("GET /api/v1/records", s.listRecords)
	mux.HandleFunc("POST /api/v1/records", s.createRecord)
	mux.HandleFunc("PUT /api/v1/records/{kind}/{id}", s.updateRecord)
	mux.HandleFunc("DELETE /api/v1/records/{kind}/{id}", s.deleteRecord)
}

func (s *server) registerAdapterRoutes(mux *http.ServeMux) {
	// QQ authenticates this public endpoint with Ed25519, not admin cookies.
	if s.adapterManager != nil {
		mux.HandleFunc("POST /callbacks/qq/{id}", s.adapterManager.Webhook)
	}
	mux.HandleFunc("GET /api/v1/social/groups", s.socialGroups)
	mux.HandleFunc("PUT /api/v1/social/groups/{id}/{peerType}/{peerId}", s.saveSocialGroup)
	mux.HandleFunc("PUT /api/v1/adapter/{id}/enabled", s.adapterEnabled)
	mux.HandleFunc("DELETE /api/v1/adapter/{id}", s.deleteAdapter)
	mux.HandleFunc("GET /api/v1/adapter/types", s.adapterTypes)
	mux.HandleFunc("GET /api/v1/adapter/list", s.adapters)
	mux.HandleFunc("POST /api/v1/adapter/create", s.createAdapter)
	mux.HandleFunc("PUT /api/v1/adapter/{id}", s.updateAdapter)
	mux.HandleFunc("POST /api/v1/adapter/{id}/start", s.adapterStart)
	mux.HandleFunc("POST /api/v1/adapter/{id}/stop", s.adapterStop)
	mux.HandleFunc("POST /api/v1/adapter/{id}/test", s.adapterTest)
	mux.HandleFunc("POST /api/v1/adapter/{id}/restart", s.adapterRestart)
	mux.HandleFunc("GET /api/v1/adapter/{id}/status", s.adapterStatus)
	mux.HandleFunc("GET /api/v1/adapter/{id}/capabilities", s.adapterCapabilities)
	mux.HandleFunc("POST /api/v1/adapter/{id}/send", s.adapterSend)
	mux.HandleFunc("GET /api/v1/adapter/{id}/groups", s.adapterGroups)
}

func (s *server) registerLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/logs", s.recentLogs)
	mux.HandleFunc("GET /api/v1/logs/status", s.logStatus)
	mux.HandleFunc("PUT /api/v1/logs/settings", s.updateLogSettings)
}

func (s *server) registerBridgeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/bridge/status", s.bridgeStatuses)
	mux.HandleFunc("GET /api/v1/bridge/{id}/status", s.bridgeStatus)
	mux.HandleFunc("POST /api/v1/bridge/{id}/send", s.bridgeSend)
	mux.HandleFunc("POST /api/v1/servers/{id}/token", s.rotateServerToken)
}

func (s *server) registerBindingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/bindings", s.listBindings)
	mux.HandleFunc("POST /api/v1/bindings/challenges", s.bindingChallenges)
	mux.HandleFunc("POST /api/v1/bindings/confirm", s.confirmBinding)
	mux.HandleFunc("DELETE /api/v1/bindings/{id}", s.deleteBinding)
	mux.HandleFunc("GET /api/v1/bindings/audit", s.bindingAudit)
	mux.HandleFunc("GET /api/v1/bindings/settings", s.bindingSettings)
	mux.HandleFunc("PUT /api/v1/bindings/settings", s.updateBindingSettings)
}

func (s *server) registerCommandDiagnosticRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/commands/validate", s.validateCommand)
	mux.HandleFunc("POST /api/v1/commands/simulate", s.simulateCommandDraft)
	mux.HandleFunc("POST /api/v1/commands/diagnose", s.diagnoseCommands)
}
