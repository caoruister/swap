package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/funnel"
)

// clientEventTargets maps public client event names to funnel stages. Only
// these names are accepted so the endpoint cannot write arbitrary stages into
// the funnel store.
var clientEventTargets = map[string]struct {
	stage  string
	source string
}{
	"wallet_connect": {stage: funnel.StageIntent, source: funnel.SourceWallet},
	"direct_open":    {stage: funnel.StageIntent, source: funnel.SourceDirect},
}

type clientEventRequest struct {
	Event string `json:"event"`
}

// clientEventsHandler records best-effort execution intent reported by the web
// client (wallet connect clicks and direct flow opens). It stores no user data
// and ignores unknown event names.
func clientEventsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req clientEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	target, ok := clientEventTargets[strings.ToLower(strings.TrimSpace(req.Event))]
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "unknown event")
		return
	}
	recordFunnelEvent(target.stage, target.source)
	w.WriteHeader(http.StatusNoContent)
}
