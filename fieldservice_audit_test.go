package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScopeDecisionCoversFieldServiceReview(t *testing.T) {
	keys := []Key{{Name: "dispatch", Scopes: []string{"account.keys.list", "pdf.generate"}}}
	for _, tc := range []struct {
		capability string
		want       bool
	}{
		{"account.keys.list", true}, {"pdf.generate", true}, {"account.balance", false},
	} {
		if got := CanReach(keys[0].Scopes, tc.capability); got != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.capability, got, tc.want)
		}
	}
}

func TestClientDecodesEnvelopeBeforeStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": map[string]string{"message": "request rejected"}})
	}))
	defer server.Close()
	c := &InfraiClient{key: "from-test", base: server.URL, http: server.Client(), sleep: func(_ time.Duration) {}}
	if err := c.do(context.Background(), http.MethodGet, "/account/keys/list", nil, nil); err == nil {
		t.Fatal("expected envelope error")
	}
}
