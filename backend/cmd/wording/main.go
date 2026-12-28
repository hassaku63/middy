// Command wording reviews the terms in the text a change adds to the app
// (ADR-0083). It reads a unified diff on standard input and writes the
// report to standard output:
//
//	git diff origin/main...HEAD | go run ./cmd/wording -glossary ../docs/glossary.md
//
// It reads the same settings as the server (internal/config: LLM_PROVIDER
// and what goes with it); with the fake provider the review finds nothing.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/hassaku63/middy/backend/internal/config"
	"github.com/hassaku63/middy/backend/internal/llm"
	"github.com/hassaku63/middy/backend/internal/llm/anthropic"
	"github.com/hassaku63/middy/backend/internal/llm/fake"
	"github.com/hassaku63/middy/backend/internal/wording"
)

func main() {
	glossary := flag.String("glossary", "../docs/glossary.md", "the glossary holding the wording policy")
	flag.Parse()
	if err := run(os.Stdout, os.Stdin, *glossary, os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(w io.Writer, diff io.Reader, glossary string, getenv func(string) string) error {
	text, err := io.ReadAll(diff)
	if err != nil {
		return err
	}
	lines := wording.AddedLines(string(text))
	var findings []wording.Finding
	if len(lines) > 0 { // nothing to read costs nothing
		if findings, err = review(glossary, lines, getenv); err != nil {
			return err
		}
	}
	_, err = io.WriteString(w, wording.Report(lines, findings))
	return err
}

func review(glossary string, lines []wording.Line, getenv func(string) string) ([]wording.Finding, error) {
	policy, err := os.ReadFile(glossary) // #nosec G304 -- the path is the operator's own flag
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		return nil, err
	}
	var client llm.Client = fake.New()
	if cfg.LLMProvider == config.LLMProviderAnthropic {
		client, err = anthropic.New(anthropic.Config{APIKey: cfg.AnthropicAPIKey, Federation: cfg.AnthropicFederation, Model: cfg.AnthropicModel, Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			return nil, err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return wording.Review(ctx, client, wording.Policy(string(policy)), lines)
}
