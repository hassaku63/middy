package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hassaku63/middy/backend/internal/config"
	"github.com/hassaku63/middy/backend/internal/llm"
)

// federatedAPI answers as GitHub's token endpoint and as the Claude API do.
// Like the API, it takes an identity token once.
type federatedAPI struct {
	mu        sync.Mutex
	issued    int
	used      map[string]bool
	exchanges []map[string]string
	// expiresIn is the lifetime of an access token, in seconds.
	expiresIn int
	// auth is the Authorization and X-Api-Key of each message request.
	auth []string
}

func (a *federatedAPI) serve(t *testing.T) config.Federation {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /identity", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer request-token" ||
			r.URL.Query().Get("audience") != "https://api.anthropic.com" || r.URL.Query().Get("api-version") != "2.0" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		a.issued++
		_, _ = fmt.Fprintf(w, `{"count":1,"value":"jwt-%d"}`, a.issued)
	})
	mux.HandleFunc("POST /v1/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || a.used[body["assertion"]] {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		a.used[body["assertion"]] = true
		a.exchanges = append(a.exchanges, body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"access-%d","token_type":"Bearer","expires_in":%d}`, len(a.exchanges), a.expiresIn)
	})
	mux.HandleFunc("POST /v1/messages", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.auth = append(a.auth, r.Header.Get("Authorization")+"|"+r.Header.Get("X-Api-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(messagesResponse("end_turn", "ok")))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	a.used = map[string]bool{}
	return config.Federation{
		RuleID: "fdrl_x", OrganizationID: "org", ServiceAccountID: "svac_x",
		IdentityURL: srv.URL + "/identity?api-version=2.0", IdentityRequestToken: "request-token",
	}
}

func federatedClient(t *testing.T, f config.Federation) *Client {
	t.Helper()
	zero := 0
	base, _, _ := strings.Cut(f.IdentityURL, "/identity")
	c, err := New(Config{Federation: f, BaseURL: base, MaxRetries: &zero})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var hello = llm.Request{Messages: []llm.Message{{Role: llm.RoleUser, Content: "x"}}}

// TestFederationSignsInWithoutAKey (ADR-0081): GitHub's identity token is
// exchanged under the rule, and the access token is kept while it lasts.
func TestFederationSignsInWithoutAKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // what is configured decides, not the environment
	api := &federatedAPI{expiresIn: 600}
	c := federatedClient(t, api.serve(t))
	for range 2 {
		if _, err := c.Complete(context.Background(), hello); err != nil {
			t.Fatal(err)
		}
	}
	if len(api.exchanges) != 1 {
		t.Fatalf("exchanges = %d, want one for both requests", len(api.exchanges))
	}
	got := api.exchanges[0]
	if got["assertion"] != "jwt-1" || got["federation_rule_id"] != "fdrl_x" ||
		got["organization_id"] != "org" || got["service_account_id"] != "svac_x" {
		t.Errorf("exchange = %v", got)
	}
	for _, auth := range api.auth {
		if auth != "Bearer access-1|" {
			t.Errorf("request signed with %q", auth)
		}
	}
}

// TestFederationTakesANewIdentityEachTime: a run longer than the access
// token, and a second process, both need an identity token not used before.
func TestFederationTakesANewIdentityEachTime(t *testing.T) {
	api := &federatedAPI{expiresIn: 1} // inside the SDK's refresh window at once
	f := api.serve(t)
	for _, c := range []*Client{federatedClient(t, f), federatedClient(t, f)} {
		for range 2 {
			if _, err := c.Complete(context.Background(), hello); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(api.exchanges) != 4 || api.issued != 4 {
		t.Errorf("exchanges = %d, identity tokens = %d, want 4 of each", len(api.exchanges), api.issued)
	}
}

func TestFederationErrorsDoNotCarryTheTokens(t *testing.T) {
	const secret = "SENTINEL-do-not-log"
	api := &federatedAPI{expiresIn: 600}
	f := api.serve(t)
	f.IdentityRequestToken = secret
	unreachable := f
	unreachable.IdentityURL = "http://127.0.0.1:1/identity"
	for name, f := range map[string]config.Federation{"refused": f, "unreachable": unreachable} {
		_, err := federatedClient(t, f).Complete(context.Background(), hello)
		if err == nil {
			t.Fatalf("%s: want an error", name)
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("%s: the error carries the token: %v", name, err)
		}
	}
}
