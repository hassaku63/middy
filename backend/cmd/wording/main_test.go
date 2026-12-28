package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithTheFakeProvider(t *testing.T) {
	glossary := filepath.Join(t.TempDir(), "glossary.md")
	if err := os.WriteFile(glossary, []byte("# 用語集\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := func(string) string { return "" }
	diff := "diff --git a/frontend/src/a.tsx b/frontend/src/a.tsx\n+++ b/frontend/src/a.tsx\n@@ -0,0 +1 @@\n+<p>文</p>\n"
	var out strings.Builder
	if err := run(&out, strings.NewReader(diff), glossary, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "読んだ行: 1") || !strings.Contains(out.String(), "指摘: 0 件") {
		t.Errorf("report:\n%s", out.String())
	}
	out.Reset()
	// Without added text the glossary is not even read.
	if err := run(&out, strings.NewReader(""), "no-such-file", env); err != nil || !strings.Contains(out.String(), "追加はありません") {
		t.Errorf("empty diff: %v\n%s", err, out.String())
	}
	if err := run(&out, strings.NewReader(diff), "no-such-file", env); err == nil {
		t.Error("a missing glossary must fail")
	}
}
