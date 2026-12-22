package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
)

func TestProviderRequestIDRequiredForBungeeAndRelay(t *testing.T) {
	withTrackingService(t,
		aggregator.NamedProvider{Name: "bungee", Provider: &stubStatusProvider{name: "bungee"}},
		aggregator.NamedProvider{Name: "relay", Provider: &stubStatusProvider{name: "relay"}},
	)

	for _, provider := range []string{"bungee", "relay"} {
		t.Run(provider+" track", func(t *testing.T) {
			body := `{
				"provider":"` + provider + `",
				"tx_hash":"0xabc",
				"sender":"` + validEvmSender + `",
				"recipient":"` + validEvmSender + `",
				"from_chain_id":"eip155:8453",
				"to_chain_id":"eip155:42161"
			}`
			req := httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(body))
			w := httptest.NewRecorder()
			swapTrackHandler(w, req)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "provider_request_id") {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
		t.Run(provider+" stateless status", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/swap/status?provider="+provider+"&tx_hash=0xabc", nil)
			w := httptest.NewRecorder()
			swapStatusHandler(w, req)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "provider_request_id") {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}
