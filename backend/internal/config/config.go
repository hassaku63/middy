// Package config loads server configuration from the environment.
//
// Every setting has a safe local default so that `go run ./cmd/server`
// works with no environment at all. Secrets are never defaulted.
package config

import (
	"errors"
	"fmt"
	"strconv"
)

// Supported LLM providers.
const (
	LLMProviderFake = "fake"
	// LLMProviderAnthropic uses internal/llm/anthropic (requires ANTHROPIC_API_KEY,
	// or a federation rule in a GitHub Actions job).
	LLMProviderAnthropic = "anthropic"
)

// Config holds all runtime settings for the server.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port int
	// LLMProvider selects the llm.Client implementation ("fake" or "anthropic").
	LLMProvider string
	// AnthropicAPIKey is read only when LLMProvider is "anthropic".
	AnthropicAPIKey string
	// AnthropicFederation signs in without a key; read only when there is none.
	AnthropicFederation Federation
	// AnthropicModel is the model id used by the Anthropic adapter.
	AnthropicModel string
}

// Federation is what a GitHub Actions job needs to use the Claude API
// without a key (ADR-0081): the IDs of the rule that trusts the job, and
// where the job gets its identity token.
type Federation struct {
	RuleID         string // ANTHROPIC_FEDERATION_RULE_ID
	OrganizationID string // ANTHROPIC_ORGANIZATION_ID
	// ServiceAccountID and WorkspaceID are optional: the first is checked
	// against the rule's, the second picks one of a rule's workspaces.
	ServiceAccountID string // ANTHROPIC_SERVICE_ACCOUNT_ID
	WorkspaceID      string // ANTHROPIC_WORKSPACE_ID
	// IdentityURL and IdentityRequestToken are given by GitHub to a job
	// with the id-token: write permission.
	IdentityURL          string // ACTIONS_ID_TOKEN_REQUEST_URL
	IdentityRequestToken string // ACTIONS_ID_TOKEN_REQUEST_TOKEN
}

// loadFederation reads the federation settings; the zero value when no
// rule is set.
func loadFederation(getenv func(string) string) (Federation, error) {
	f := Federation{
		RuleID:               getenv("ANTHROPIC_FEDERATION_RULE_ID"),
		OrganizationID:       getenv("ANTHROPIC_ORGANIZATION_ID"),
		ServiceAccountID:     getenv("ANTHROPIC_SERVICE_ACCOUNT_ID"),
		WorkspaceID:          getenv("ANTHROPIC_WORKSPACE_ID"),
		IdentityURL:          getenv("ACTIONS_ID_TOKEN_REQUEST_URL"),
		IdentityRequestToken: getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN"),
	}
	switch {
	case f.RuleID == "":
		return Federation{}, nil
	case f.OrganizationID == "":
		return Federation{}, errors.New("ANTHROPIC_ORGANIZATION_ID is required with ANTHROPIC_FEDERATION_RULE_ID")
	case f.IdentityURL == "" || f.IdentityRequestToken == "":
		return Federation{}, errors.New("ANTHROPIC_FEDERATION_RULE_ID needs a GitHub Actions job with the id-token: write permission")
	}
	return f, nil
}

// Addr returns the listen address in host:port form.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

// Load reads configuration using getenv (usually os.Getenv). Passing the
// lookup function in makes Load trivially testable.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:            8080,
		LLMProvider:     LLMProviderFake,
		AnthropicAPIKey: getenv("ANTHROPIC_API_KEY"),
		AnthropicModel:  "claude-opus-5-5",
	}

	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p <= 0 || p > 65535 {
			return Config{}, fmt.Errorf("PORT must be an integer in 1..65535, got %q", v)
		}
		cfg.Port = p
	}
	if v := getenv("LLM_PROVIDER"); v != "" {
		cfg.LLMProvider = v
	}
	if v := getenv("ANTHROPIC_MODEL"); v != "" {
		cfg.AnthropicModel = v
	}

	switch cfg.LLMProvider {
	case LLMProviderFake:
	case LLMProviderAnthropic:
		if cfg.AnthropicAPIKey != "" {
			break
		}
		f, err := loadFederation(getenv)
		if err != nil {
			return Config{}, err
		}
		if f == (Federation{}) {
			return Config{}, fmt.Errorf("ANTHROPIC_API_KEY is required when LLM_PROVIDER=%s", LLMProviderAnthropic)
		}
		cfg.AnthropicFederation = f
	default:
		return Config{}, fmt.Errorf("unknown LLM_PROVIDER %q", cfg.LLMProvider)
	}

	return cfg, nil
}
