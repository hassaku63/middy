package wording

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hassaku63/middy/backend/internal/llm"
	"github.com/hassaku63/middy/backend/internal/llm/fake"
)

const diff = `diff --git a/backend/internal/music/pattern/data/styles.json b/backend/internal/music/pattern/data/styles.json
--- a/backend/internal/music/pattern/data/styles.json
+++ b/backend/internal/music/pattern/data/styles.json
@@ -10,1 +12,2 @@
-      "name": "前の名前",
+      "name": "歩くベース",
+      "id": "soul",
diff --git a/frontend/src/app/App.tsx b/frontend/src/app/App.tsx
--- a/frontend/src/app/App.tsx
+++ b/frontend/src/app/App.tsx
@@ -1 +1,3 @@
+// コメントは画面に出ない
+++ 増分の記号で始まる行
+<p>弾む</p>
diff --git a/frontend/src/app/App.test.tsx b/frontend/src/app/App.test.tsx
--- a/frontend/src/app/App.test.tsx
+++ b/frontend/src/app/App.test.tsx
@@ -1 +1 @@
+<p>テスト</p>
diff --git a/docs/README.md b/docs/README.md
--- a/docs/README.md
+++ b/docs/README.md
@@ -1 +1 @@
+文書は対象外
`

func TestAddedLines(t *testing.T) {
	got := AddedLines(diff)
	want := []Line{
		{"backend/internal/music/pattern/data/styles.json", 12, `"name": "歩くベース",`},
		{"frontend/src/app/App.tsx", 2, "++ 増分の記号で始まる行"},
		{"frontend/src/app/App.tsx", 3, "<p>弾む</p>"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPolicyIsTheWordingSection(t *testing.T) {
	got, err := Policy("# 案内\n\n### 日本語の用語\n\n決まり\n\n## 4. 次の節\nほか\n")
	if err != nil || got != "決まり" {
		t.Errorf("policy = %q, %v", got, err)
	}
	if _, err := Policy("# 案内\n"); err == nil {
		t.Error("a guide without the section must fail")
	}
}

// TestTheGuideHasThePolicy keeps AGENTS.md and the reviewer together: a
// renamed or removed heading fails here, not silently in CI.
func TestTheGuideHasThePolicy(t *testing.T) {
	guide, err := os.ReadFile("../../../AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	policy, err := Policy(string(guide))
	if err != nil || !strings.Contains(policy, "元の用語を主にする") {
		t.Errorf("policy = %q, %v", policy, err)
	}
}

func TestReviewAndReport(t *testing.T) {
	lines := AddedLines(diff)
	client := fake.New(llm.Response{Text: `{"findings":[{"line":1,"quote":"歩くベース|<b>@x","suggest":"ウォーキング・ベース","why":"言い換え"},{"line":9,"quote":"x","suggest":"y","why":"no such line"}]}`})
	findings, err := Review(context.Background(), client, "方針の本文", lines)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 {
		t.Fatalf("a finding outside the lines must be dropped: %+v", findings)
	}
	req := client.Requests()[0]
	if !strings.Contains(req.System, "方針の本文") || !strings.Contains(req.Messages[0].Content, "1 (backend/internal/music/pattern/data/styles.json)") || req.OutputSchema == nil {
		t.Errorf("request: %+v", req)
	}
	report := Report(lines, findings)
	for _, want := range []string{"指摘: 1 件", "`backend/internal/music/pattern/data/styles.json:12`", "歩くベース\\|&lt;b>@\u200bx", "ウォーキング・ベース"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestReportWithoutLinesOrOverTheLimit(t *testing.T) {
	if got := Report(nil, nil); !strings.Contains(got, "追加はありません") {
		t.Errorf("empty: %s", got)
	}
	if got := Report(make([]Line, MaxLines+5), nil); !strings.Contains(got, "読まなかった行: 5") {
		t.Errorf("over: %s", got)
	}
}

func TestReviewRefusesAnUnreadableAnswer(t *testing.T) {
	for _, answer := range []string{"not json", ""} {
		client := fake.New(llm.Response{Text: answer})
		if _, err := Review(context.Background(), client, "", []Line{{"a", 1, "文"}}); err == nil {
			t.Errorf("%q: want an error", answer)
		}
	}
}
