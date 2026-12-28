package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/hassaku63/middy/backend/internal/config"
)

// identityAudience is the audience the federation rule expects in the
// identity token.
const identityAudience = "https://api.anthropic.com"

// identityTimeout bounds one request for an identity token.
const identityTimeout = 10 * time.Second

// withFederation signs requests in with a GitHub Actions job's identity
// instead of an API key (ADR-0081). The SDK exchanges an identity token for
// an access token that lasts minutes, and does so again before it expires.
func withFederation(f config.Federation) option.RequestOption {
	return option.WithFederationTokenProvider(githubIdentity(f.IdentityURL, f.IdentityRequestToken), option.FederationOptions{
		FederationRuleID: f.RuleID,
		OrganizationID:   f.OrganizationID,
		ServiceAccountID: f.ServiceAccountID,
		WorkspaceID:      f.WorkspaceID,
	})
}

// githubIdentity asks GitHub for a new identity token on every call: one
// expires in about five minutes and can be exchanged only once, so neither
// a long run nor a second process can use one fetched up front. Its errors
// carry neither the request's token nor the answer.
func githubIdentity(requestURL, requestToken string) option.IdentityTokenFunc {
	client := &http.Client{Timeout: identityTimeout}
	return func(ctx context.Context) (string, error) {
		u, err := url.Parse(requestURL)
		if err != nil {
			return "", errors.New("anthropic: the identity token's URL is not a URL")
		}
		q := u.Query()
		q.Set("audience", identityAudience)
		u.RawQuery = q.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return "", fmt.Errorf("anthropic: identity token request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+requestToken)
		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("anthropic: identity token: %w", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("anthropic: identity token: GitHub answered %d", resp.StatusCode)
		}
		var body struct {
			Value string `json:"value"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&body); err != nil || body.Value == "" {
			return "", errors.New("anthropic: identity token: GitHub's answer holds no token")
		}
		return body.Value, nil
	}
}
