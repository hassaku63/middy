package ideas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hassaku63/middy/backend/internal/intent"
	"github.com/hassaku63/middy/backend/internal/llm"
	"github.com/hassaku63/middy/backend/internal/llm/fake"
	"github.com/hassaku63/middy/backend/internal/music"
	"github.com/hassaku63/middy/backend/internal/music/pattern"
)

const goodIntent = `{
  "summary": "雨の日曜の午後。静かで少し切ない。",
  "mood": ["静か", "切ない"],
  "candidates": [
    {"title": "窓辺の雨", "key": {"tonic": 9, "mode": "minor"}, "tempoBpm": 72,
     "progression": ["i", "VI", "III", "VII"], "beatsPerChord": 4, "reason": "短調で落ち着いた切なさ。"},
    {"title": "午後の光", "key": {"tonic": 5, "mode": "major"}, "tempoBpm": 80,
     "progression": ["Imaj7", "vi7", "ii7", "V7"], "beatsPerChord": 2, "reason": "七の和音で柔らかく。"}
  ]
}`

const badIntent = `{"summary": "x", "mood": [], "candidates": [
  {"title": "見出し", "key": {"tonic": 0, "mode": "major"}, "tempoBpm": 500, "progression": ["bIII"], "beatsPerChord": 4, "reason": "理由"}
]}`

func user(text string) Message { return Message{Role: llm.RoleUser, Content: text} }

func TestImagineRendersEveryCandidate(t *testing.T) {
	client := fake.New(llm.Response{Text: goodIntent})
	res, err := New(client).Imagine(context.Background(), []Message{user("雨の日曜の午後")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	if res.Reply != "雨の日曜の午後。静かで少し切ない。" || len(res.Mood) != 2 {
		t.Fatalf("unexpected reply/mood: %+v", res)
	}
	if res.Retry != "" {
		t.Errorf("no retry happened, but Retry = %q", res.Retry)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("got %d candidates", len(res.Candidates))
	}
	first := res.Candidates[0]
	if first.Title != "窓辺の雨" || first.Timeline.TempoBPM != 72 || len(first.Timeline.Harmony) != 4 {
		t.Fatalf("first candidate not rendered: %+v", first)
	}
	if first.Timeline.Harmony[0].RomanNumeral != "i" || first.Timeline.Harmony[0].Analysis == nil {
		t.Fatalf("timeline not analysed: %+v", first.Timeline.Harmony[0])
	}
	// 8 chords of 2 beats = 16 beats.
	if got := res.Candidates[1].Timeline.LengthTicks(); got != 8*480 {
		t.Fatalf("second candidate length = %d", got)
	}

	// The request carried the system prompt, the schema and the user text.
	reqs := client.Requests()
	if len(reqs) != 1 || reqs[0].System == "" || reqs[0].OutputSchema == nil || reqs[0].Messages[0].Content != "雨の日曜の午後" {
		t.Fatalf("unexpected request: %+v", reqs)
	}
}

func TestImagineRetriesOnceWithTheValidationErrors(t *testing.T) {
	client := fake.New(llm.Response{Text: badIntent}, llm.Response{Text: goodIntent})
	res, err := New(client).Imagine(context.Background(), []Message{user("雨")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("retry result not used: %+v", res)
	}
	if !strings.Contains(res.Retry, "bIII") {
		t.Errorf("the result must say why the first answer was not used: %q", res.Retry)
	}
	reqs := client.Requests()
	if len(reqs) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(reqs))
	}
	retry := reqs[1].Messages
	if len(retry) != 3 || retry[1].Role != llm.RoleAssistant || retry[1].Content != badIntent {
		t.Fatalf("retry must quote the bad answer as the assistant turn: %+v", retry)
	}
	if !strings.Contains(retry[2].Content, "tempoBpm") || !strings.Contains(retry[2].Content, "bIII") {
		t.Fatalf("retry must carry the validation errors: %q", retry[2].Content)
	}
}

func TestImagineGivesUpAfterTheRetry(t *testing.T) {
	client := fake.New(llm.Response{Text: badIntent}, llm.Response{Text: "not json at all"})
	_, err := New(client).Imagine(context.Background(), []Message{user("雨")})
	if !errors.Is(err, ErrInvalidOutput) {
		t.Fatalf("want ErrInvalidOutput, got %v", err)
	}
	if len(client.Requests()) != 2 {
		t.Fatalf("exactly one retry expected, got %d requests", len(client.Requests()))
	}
}

func TestImagineReportsProviderFailures(t *testing.T) {
	// Exhaust the script so the next call fails with ErrNoScriptedResponse.
	client := fake.New(llm.Response{Text: goodIntent})
	_, _ = client.Complete(context.Background(), llm.Request{})
	_, err := New(client).Imagine(context.Background(), []Message{user("x")})
	if !errors.Is(err, ErrLLMUnavailable) {
		t.Fatalf("want ErrLLMUnavailable, got %v", err)
	}
}

func TestImagineValidatesTheConversation(t *testing.T) {
	svc := New(fake.New(llm.Response{Text: goodIntent}))
	tests := []struct {
		name string
		msgs []Message
		want string
	}{
		{"empty", nil, "must not be empty"},
		{"ends with assistant", []Message{user("a"), {Role: llm.RoleAssistant, Content: "b"}}, "last message must be from the user"},
		{"bad role", []Message{{Role: "system", Content: "x"}}, "role must be user or assistant"},
		{"blank", []Message{user("   ")}, "content is empty"},
		{"too long", []Message{user(strings.Repeat("あ", MaxMessageRunes+1))}, "too long"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Imagine(context.Background(), tt.msgs)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want %q, got %v", tt.want, err)
			}
			// The caller can branch on it, and the text names the package once (#228).
			if !errors.Is(err, ErrInvalidConversation) || strings.Count(err.Error(), "ideas:") != 1 {
				t.Errorf("error = %q: want ErrInvalidConversation with one ideas: prefix", err)
			}
		})
	}
}

func TestUnscriptedFakeProducesRenderableSamples(t *testing.T) {
	svc := New(fake.New())
	for _, text := range []string{"雨の日曜の午後", "出発の朝、晴れ"} {
		res, err := svc.Imagine(context.Background(), []Message{user(text)})
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if len(res.Candidates) < 1 {
			t.Fatalf("%q: no candidates", text)
		}
	}
	rainy, _ := svc.Imagine(context.Background(), []Message{user("雨")})
	sunny, _ := svc.Imagine(context.Background(), []Message{user("晴れ")})
	if rainy.Candidates[0].Key.Mode == sunny.Candidates[0].Key.Mode {
		t.Fatal("samples should differ by mood keywords")
	}
}

func TestResultJSONShape(t *testing.T) {
	res, err := New(fake.New(llm.Response{Text: goodIntent})).Imagine(context.Background(), []Message{user("雨")})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"reply"`, `"mood"`, `"candidates"`, `"title"`, `"timeline"`, `"romanNumeral"`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("JSON should contain %s", key)
		}
	}
}

func TestImagineAppliesCandidatePatterns(t *testing.T) {
	withPatterns := strings.Replace(goodIntent, `"beatsPerChord": 4, "reason": "短調で落ち着いた切なさ。"`,
		`"beatsPerChord": 4, "reason": "短調で落ち着いた切なさ。", "accompaniment": "arpeggio", "drums": "eight-beat"`, 1)
	res, err := New(fake.New(llm.Response{Text: withPatterns})).Imagine(context.Background(), []Message{user("雨")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	first := res.Candidates[0]
	if len(first.Timeline.Tracks) != 2 || first.Timeline.Tracks[1].Channel != 9 {
		t.Fatalf("patterns not applied: %+v", first.Timeline.Tracks)
	}
	if first.Timeline.Rhythm == nil || first.Timeline.Rhythm.Drums == nil {
		t.Fatal("rhythm explanation missing")
	}
	if first.Timeline.Harmony[0].Analysis == nil {
		t.Fatal("harmony analysis must survive pattern application")
	}
	// The second candidate has no patterns and stays block chords.
	if second := res.Candidates[1]; len(second.Timeline.Tracks) != 1 || second.Timeline.Rhythm != nil {
		t.Fatalf("unexpected patterns on second candidate: %+v", second.Timeline.Tracks)
	}
}

// TestImagineAddsTheTensionsTheCandidateAsks (BL-202): a candidate's
// tensions reach the engine, which records them in the rhythm.
func TestImagineAddsTheTensionsTheCandidateAsks(t *testing.T) {
	withTensions := strings.Replace(goodIntent, `"beatsPerChord": 4, "reason": "短調で落ち着いた切なさ。"`,
		`"beatsPerChord": 4, "reason": "短調で落ち着いた切なさ。", "accompaniment": "pulse", "tensions": "9"`, 1)
	res, err := New(fake.New(llm.Response{Text: withTensions})).Imagine(context.Background(), []Message{user("雨")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	r := res.Candidates[0].Timeline.Rhythm
	if r == nil || r.Tensions == nil || r.Tensions.ID != "9" {
		t.Fatalf("tensions not applied: %+v", r)
	}
	if !strings.Contains(SystemPrompt(), "tensions を書く") {
		t.Fatal("the prompt must offer the tensions")
	}
}

func TestSystemPromptListsTheCatalogue(t *testing.T) {
	p := SystemPrompt()
	for _, id := range []string{"block", "arpeggio", "strum", "eight-beat", "bossa"} {
		if !strings.Contains(p, "- "+id+":") {
			t.Errorf("prompt should list %s", id)
		}
	}
	if SystemPrompt() != p {
		t.Error("prompt must be stable across calls (caching)")
	}
}

func TestImagineSwingsWhenTheCandidateAsks(t *testing.T) {
	// The unscripted fake swings its first candidate on a swing word.
	res, err := New(fake.New()).Imagine(context.Background(), []Message{user("ジャズっぽく")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	first := res.Candidates[0]
	if first.Feel != "swing" || first.Timeline.Rhythm == nil || first.Timeline.Rhythm.Feel == nil {
		t.Fatalf("swing not applied: feel=%q rhythm=%+v", first.Feel, first.Timeline.Rhythm)
	}
	if !strings.Contains(SystemPrompt(), "swing") {
		t.Fatal("the prompt must offer the feels")
	}
}

func TestImagineKeepsWhatCouldNotBeExpressed(t *testing.T) {
	withNote := func(note string) string {
		return strings.Replace(goodIntent, `"summary": "雨の日曜の午後。静かで少し切ない。",`,
			`"summary": "雨の日曜の午後。静かで少し切ない。", "unconstrained": "`+note+`",`, 1)
	}
	for _, tc := range []struct{ note, want string }{
		{"  sus2 は使えないので、sus4 で近づけています。 ", "sus2 は使えないので、sus4 で近づけています。"},
		{"なし", ""},
		{"なし。", ""},
	} {
		client := fake.New(llm.Response{Text: withNote(tc.note)})
		res, err := New(client).Imagine(context.Background(), []Message{user("雨")})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(client.Requests()[0].OutputSchema), "unconstrained") {
			t.Fatal("the request must ask for the unconstrained field")
		}
		if res.Unconstrained != tc.want {
			t.Errorf("%q: got %q, want %q", tc.note, res.Unconstrained, tc.want)
		}
	}
}

// TestImagineRendersSixEight: the fake answers a rocking image in 6/8; the
// service renders it in dotted-quarter beats with the tempo of the beat
// (ADR-0017, ADR-0019), and the prompt lists the 6/8 catalogue.
func TestImagineRendersSixEight(t *testing.T) {
	res, err := New(fake.New()).Imagine(context.Background(), []Message{user("ゆりかごの子守唄")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	for _, c := range res.Candidates {
		tl := c.Timeline
		if tl.TimeSignature != music.SixEight || tl.TempoBPM != c.TempoBPM {
			t.Fatalf("%s: meter %v at %v BPM", c.Title, tl.TimeSignature, tl.TempoBPM)
		}
		want := music.Tick(c.BeatsPerChord) * 720 // dotted quarters
		if d := tl.Harmony[0].Duration; d != want {
			t.Errorf("%s: a chord of %d beats lasts %d ticks, want %d", c.Title, c.BeatsPerChord, d, want)
		}
	}
	p := SystemPrompt()
	for _, want := range []string{"6/8 で使える伴奏のパターン", "- rocking-6:", "- jig:", "付点 4 分"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}

// TestReasonSpeaksOnlyOfWhatSounds (#128): the reason is the listening
// guide to this example, so the prompt and the schema keep it to what the
// example plays; instruments it does not play, or a melody, stay out.
func TestReasonSpeaksOnlyOfWhatSounds(t *testing.T) {
	p := SystemPrompt()
	for _, want := range []string{"reason は、この例で実際に鳴るもの", "鳴らない楽器", "メロディ"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if !strings.Contains(string(intent.Schema), "この例で鳴るものだけ") {
		t.Error("the schema's reason should say it speaks only of what the example plays")
	}
}

// TestPromptAsksForClaimsTheChordsBearOut (BL-171, ADR-0034): the reason
// and reply claim only what the candidate's chords show, name chords as
// they sound, and use a progression's name only when its defining chords
// are there. The definitions the prompt gives must be numerals the engine
// reads, spelled as the prompt says.
func TestPromptAsksForClaimsTheChordsBearOut(t *testing.T) {
	p := SystemPrompt()
	for _, want := range []string{"この候補のコードの並びで確かめられることだけ", "すぐ次に来るときだけ", "その呼び名を決めているコードの並びを含むときだけ", "実際の差のとおりに"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	c := music.Key{Tonic: music.C, Mode: music.Major}
	for label, symbol := range map[string]string{"subV7/vi": "Bb7", "V7/vi": "E7", "V7/IV": "C7", "IVmaj7": "Fmaj7", "vi7": "Am7", "iii": "Em"} {
		if _, got, ok := chordOf(c, label); !ok || got != symbol {
			t.Errorf("C major %s = %q (%v), the prompt says %s", label, got, ok, symbol)
		}
	}
}

// TestPromptListsTheSeventhsOfMinor (BL-383, #566): most retries were a
// seventh of the wrong quality in minor. The list the prompt gives is the
// engine's, and the labels it rules out are ones the engine refuses.
func TestPromptListsTheSeventhsOfMinor(t *testing.T) {
	key := music.Key{Tonic: music.A, Mode: music.Minor}
	labels := []string{"i7", "iiø7", "IIImaj7", "iv7", "v7", "VImaj7", "VII7"}
	var symbols []string
	for i, label := range labels {
		_, symbol, ok := chordOf(key, label)
		if !ok {
			t.Fatalf("A minor %s is not a chord", label)
		}
		if diatonic, err := key.Diatonic(i+1, true); err != nil || diatonic.String() != symbol {
			t.Errorf("degree %d is %v (%v), the prompt says %s (%s)", i+1, diatonic, err, label, symbol)
		}
		symbols = append(symbols, symbol)
	}
	want := strings.Join(labels, "・") + "（A minor なら " + strings.Join(symbols, "・") + "）"
	if !strings.Contains(SystemPrompt(), want) {
		t.Errorf("prompt lacks %q", want)
	}
	for _, label := range []string{"VIImaj7", "VI7", "III7"} {
		if _, err := music.CanonicalLabel(key, label); err == nil {
			t.Errorf("the prompt rules out %s, but the engine takes it", label)
		}
	}
}

// TestPromptTellsTheSlashDegreeFromTheInversion (BL-188, #272): the slash
// is the key's degree, not the chord's; the prompt's examples are what the
// engine builds.
func TestPromptTellsTheSlashDegreeFromTheInversion(t *testing.T) {
	if p := SystemPrompt(); !strings.Contains(p, "転回形）と取り違えない") {
		t.Error("prompt lacks the warning about the slash degree")
	}
	c := music.Key{Tonic: music.C, Mode: music.Major}
	f := music.Key{Tonic: music.F, Mode: music.Major}
	for _, tc := range []struct {
		key           music.Key
		label, symbol string
	}{{c, "V/7", "G/B"}, {c, "V/3", "G/E"}, {f, "V/3", "C/A"}} {
		if _, got, ok := chordOf(tc.key, tc.label); !ok || got != tc.symbol {
			t.Errorf("%v %s = %q (%v), the prompt says %s", tc.key, tc.label, got, ok, tc.symbol)
		}
	}
}

// TestPromptSteersCelticAwayFromPopGrooves (BL-107, #131): the prompt lists
// the reel and bodhrán patterns and keeps the eight-beat kit off Celtic examples.
func TestPromptSteersCelticAwayFromPopGrooves(t *testing.T) {
	p := SystemPrompt()
	for _, want := range []string{"- reel:", "- bodhran:", "drums を bodhran", "ケルトの例には使わない", "- drone:", "accompaniment を drone"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	res, err := New(fake.New()).Imagine(context.Background(), []Message{user("アイルランドのパブのケルト音楽")})
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Candidates[0]; c.Accompaniment != "reel" || c.Drums != "bodhran" {
		t.Errorf("the fake's Celtic reel should use the Celtic patterns: %s / %s", c.Accompaniment, c.Drums)
	}
}

// TestImagineRendersPerChordBeats (BL-109): a candidate's beats give each
// chord its own length; the prompt says how to write them.
func TestImagineRendersPerChordBeats(t *testing.T) {
	const held = `{"summary": "要約", "mood": [], "candidates": [
	  {"title": "見出し", "key": {"tonic": 2, "mode": "dorian"}, "tempoBpm": 112,
	   "progression": ["i", "IV", "i", "VII"], "beatsPerChord": 4, "beats": [8, 4, 2, 2], "reason": "理由"}]}`
	res, err := New(fake.New(llm.Response{Text: held})).Imagine(context.Background(), []Message{user("ケルト")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	var durations []music.Tick
	for _, h := range res.Candidates[0].Timeline.Harmony {
		durations = append(durations, h.Duration)
	}
	if got := fmt.Sprint(durations); got != "[3840 1920 960 960]" {
		t.Errorf("durations = %s, want two bars, a bar, two beats, two beats", got)
	}
	if !strings.Contains(SystemPrompt(), "beats に progression と同じ数の長さ") {
		t.Error("the prompt should explain beats")
	}
}

// TestPromptSteersJazzToTheRide (BL-081): the prompt lists the jazz
// patterns and asks for them, with swing, on a jazz image.
func TestPromptSteersJazzToTheRide(t *testing.T) {
	p := SystemPrompt()
	for _, want := range []string{"- comp:", "- jazz-ride:", "drums を jazz-ride", "8 ビートとボサノバのドラムはジャズには使わない", "- jazz-waltz:", "drums を jazz-waltz"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}

// TestFakeGraduationUsesSlashChords (BL-116): the fake's graduation answer
// renders its slash chords with the bass and the line explained.
func TestFakeGraduationUsesSlashChords(t *testing.T) {
	res, err := New(fake.New()).Imagine(context.Background(), []Message{user("卒業式の合唱曲")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	tl := res.Candidates[0].Timeline
	if h := tl.Harmony[1]; h.Symbol != "C/B" || h.Bass == nil {
		t.Errorf("second chord should be C/B with its bass: %+v", h)
	}
	if !strings.Contains(tl.Overview.Flow, "ベースが C → B → A → G → F → E → D と順に下がる") {
		t.Errorf("the flow should name the falling bass: %s", tl.Overview.Flow)
	}
	if !strings.Contains(res.Candidates[1].Timeline.Overview.Flow, "ライン・クリシェ") {
		t.Errorf("the second candidate is a line cliché: %s", res.Candidates[1].Timeline.Overview.Flow)
	}
}

// TestPromptListsTheStyles (BL-082): the prompt lists each style with the
// patterns that belong to it, generated from the catalogue.
func TestPromptListsTheStyles(t *testing.T) {
	p := SystemPrompt()
	for _, want := range []string{"最初にスタイルを選び", "- celtic: ケルト。", "ドラム: bodhran, jig, six-eight", "- jazz: ジャズ。"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}

// TestSwingWithoutAPatternIsNotShown (review of BL-076): a swing feel on
// block chords has nothing to act on, so the candidate does not claim it.
func TestSwingWithoutAPatternIsNotShown(t *testing.T) {
	in := `{"summary": "要約", "mood": [], "candidates": [{"title": "見出し", "style": "jazz", "key": {"tonic": 0, "mode": "major"}, "tempoBpm": 120, "progression": ["ii7", "V7", "Imaj7"], "beatsPerChord": 4, "reason": "理由", "feel": "swing"}]}`
	res, err := New(fake.New(llm.Response{Text: in})).Imagine(context.Background(), []Message{{Role: llm.RoleUser, Content: "jazz"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Candidates[0].Feel; got != "" {
		t.Errorf("no pattern swings, yet the candidate says %q", got)
	}
}

// TestAPhrygianAnswerIsExplained (BL-189): the model may answer in phrygian,
// and the engine explains its II as the chord that marks the mode.
func TestAPhrygianAnswerIsExplained(t *testing.T) {
	text := answer(t, map[string]any{"tonic": 4, "mode": "phrygian"}, "フラメンコのイメージですね。",
		"II から主和音へ半音で下りる、フリジアンの響きです。", "i", "II", "III", "II")
	res, err := New(fake.New(llm.Response{Text: text})).Imagine(context.Background(), []Message{user("フラメンコ")})
	if err != nil {
		t.Fatalf("Imagine: %v", err)
	}
	c := res.Candidates[0]
	if c.Timeline.Key.Mode != music.Phrygian || c.Timeline.Harmony[1].Symbol != "F" {
		t.Fatalf("key %v, II = %q", c.Timeline.Key, c.Timeline.Harmony[1].Symbol)
	}
	if !strings.Contains(c.Timeline.Harmony[1].Analysis.Explanation, "フリジアンらしい終わり方") {
		t.Errorf("II lacks the phrygian cadence: %s", c.Timeline.Harmony[1].Analysis.Explanation)
	}
}

// TestPromptNamesOnlyCatalogueIDs (BL-180, #207): where the prompt's own
// text recommends a pattern by id ("accompaniment を reel"), the id is in
// the catalogue, so adding or renaming a pattern cannot leave the prompt
// pointing at nothing.
func TestPromptNamesOnlyCatalogueIDs(t *testing.T) {
	known := map[string]map[string]bool{"accompaniment": {}, "drums": {}, "feel": {}}
	for _, a := range pattern.Accompaniments() {
		known["accompaniment"][a.ID] = true
	}
	for _, d := range pattern.DrumPatterns() {
		known["drums"][d.ID] = true
	}
	for _, f := range pattern.Feels() {
		known["feel"][string(f.ID)] = true
	}
	named := regexp.MustCompile(`(accompaniment|drums|feel) を ([a-z0-9-]+)(?: か ([a-z0-9-]+))?`)
	found := 0
	for _, m := range named.FindAllStringSubmatch(SystemPrompt(), -1) {
		for _, id := range m[2:] {
			if id == "" {
				continue
			}
			found++
			if !known[m[1]][id] {
				t.Errorf("the prompt names %s %q, which is not in the catalogue", m[1], id)
			}
		}
	}
	if found < 8 {
		t.Errorf("found %d named ids; the pattern no longer reads the prompt", found)
	}
}

// TestPromptTellsWhichStylesAddTensions (#307): the model is told that the
// engine adds tensions through the style, and which styles do, rather than
// that tensions cannot be had.
func TestPromptTellsWhichStylesAddTensions(t *testing.T) {
	p := SystemPrompt()
	if strings.Contains(p, "テンションは、エンジンが描画・分析できない") {
		t.Error("the prompt still says tensions cannot be had")
	}
	for _, st := range pattern.Styles() {
		line := ""
		for _, l := range strings.Split(p, "\n") {
			if strings.HasPrefix(l, "- "+st.ID+": ") {
				line = l
			}
		}
		if has := strings.Contains(line, "テンション: "); has != (st.Tensions != nil) {
			t.Errorf("style %s: tension note %v, want %v: %s", st.ID, has, st.Tensions != nil, line)
		}
	}
}
