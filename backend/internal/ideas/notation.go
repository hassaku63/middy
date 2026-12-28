package ideas

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hassaku63/middy/backend/internal/music"
	"github.com/hassaku63/middy/backend/internal/music/pattern"
)

// The model writes in its own notation: the catalogue ids it chose from, a
// tonic by its sharp name, "b" for ♭. The learner reads those words beside
// a screen that shows names and spells by the key, so they are rewritten to
// match (ADR-0085). Only what has one reading is rewritten.

// asShown rewrites the model's words to the screen's notation.
func asShown(res Result) Result {
	chosen := map[string]bool{}
	for _, c := range res.Candidates {
		for _, id := range choices(c) {
			chosen[id] = true
		}
	}
	all := spellingsOf(res.Candidates)
	res.Reply = rewrite(res.Reply, all, chosen)
	res.Unconstrained = rewrite(res.Unconstrained, all, chosen)
	res.Candidates = append([]Candidate(nil), res.Candidates...)
	for i := range res.Candidates {
		c := &res.Candidates[i]
		spelled := spellingsOf(res.Candidates[i : i+1])
		own := map[string]bool{}
		for _, id := range choices(*c) {
			own[id] = true
		}
		c.Title = rewrite(c.Title, spelled, own)
		c.Reason = rewrite(c.Reason, spelled, own)
	}
	return res
}

func choices(c Candidate) []string {
	return []string{c.Style, c.Accompaniment, c.Drums, c.Feel}
}

func rewrite(text string, spelled map[music.PitchClass]string, chosen map[string]bool) string {
	text = nameIDs(text, chosen)
	text = flatNumerals.ReplaceAllString(text, "♭$1")
	return respell(text, spelled)
}

// flatNumerals is a "b" written for ♭ before a numeral: "bVII", not "subV7".
var flatNumerals = regexp.MustCompile(`\bb(VII|VI|V|III|II)`)

// spellingsOf is how the candidates spell each tonic, chord root and slash
// bass. A pitch class they spell differently is left out.
func spellingsOf(cs []Candidate) map[music.PitchClass]string {
	out := map[music.PitchClass]string{}
	clash := map[music.PitchClass]bool{}
	add := func(name string) {
		m := leadingName.FindStringSubmatch(name)
		if m == nil {
			return
		}
		pc := namedRoot(m[1], m[2])
		if old, ok := out[pc]; ok && old != m[0] {
			clash[pc] = true
		}
		out[pc] = m[0]
	}
	for _, c := range cs {
		add(c.Key.TonicName())
		for _, h := range c.Timeline.Harmony {
			root, bass, _ := strings.Cut(h.Symbol, "/")
			add(root)
			add(bass)
		}
	}
	for pc := range clash {
		delete(out, pc)
	}
	return out
}

var leadingName = regexp.MustCompile(`^([A-G])(##|bb|#|b|♯|♭)?`)

// writtenNote is a note name in prose with what makes it a chord or a key:
// a chord suffix, or a mode word after it. A bare letter ("Aメロ") or a
// bare accidental ("C# の音") is not rewritten.
var writtenNote = regexp.MustCompile(`([A-G])(##|bb|#|b|♯|♭)?` +
	`(?:(maj7|mMaj7|m7b5|m7♭5|m7|m6|m|7sus4|sus4|sus2|dim7|°7|ø7|7|5)|(\s*(?:メジャー|マイナー|ドリアン|ミクソリディアン|フリジアン|長調|短調|major|minor|dorian|mixolydian|phrygian)))`)

func respell(text string, spelled map[music.PitchClass]string) string {
	var b strings.Builder
	last := 0
	for _, m := range writtenNote.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		// Not part of a longer word ("R&B7", "J-C…", "Am7x").
		if start > 0 && (isAlnum(text[start-1]) || strings.IndexByte("&#-", text[start-1]) >= 0) {
			continue
		}
		if m[6] >= 0 && end < len(text) && isAlnum(text[end]) {
			continue
		}
		accidental := ""
		rootEnd := m[3]
		if m[4] >= 0 {
			accidental, rootEnd = text[m[4]:m[5]], m[5]
		}
		name, ok := spelled[namedRoot(text[m[2]:m[3]], accidental)]
		if !ok || name == normalizeNote(text[start:rootEnd]) {
			continue
		}
		b.WriteString(text[last:start])
		b.WriteString(name)
		last = rootEnd
	}
	b.WriteString(text[last:])
	return b.String()
}

func normalizeNote(s string) string {
	return strings.NewReplacer("♭", "b", "♯", "#").Replace(s)
}

func isAlnum(b byte) bool { return isASCIILetter(b) || b >= '0' && b <= '9' }

// catalogueNames maps every pattern, feel and style id to its name.
func catalogueNames() map[string]string {
	out := map[string]string{}
	for _, st := range pattern.Styles() {
		out[st.ID] = st.Name
	}
	for _, f := range pattern.Feels() {
		out[string(f.ID)] = f.Name
	}
	for _, d := range pattern.DrumPatterns() {
		out[d.ID] = d.Name
	}
	for _, a := range pattern.Accompaniments() {
		out[a.ID] = a.Name
	}
	return out
}

var asciiWord = regexp.MustCompile(`[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`)

// nameIDs writes catalogue ids as their names in 「」. A one-word id is also
// an English word ("ballad"), so it counts only when it was chosen.
func nameIDs(text string, chosen map[string]bool) string {
	names := catalogueNames()
	var b strings.Builder
	last := 0
	for _, m := range asciiWord.FindAllStringIndex(text, -1) {
		id := text[m[0]:m[1]]
		name, ok := names[id]
		if !ok || !strings.Contains(id, "-") && !chosen[id] {
			continue
		}
		before, after := text[last:m[0]], text[m[1]:]
		if !strings.HasSuffix(before, "「") {
			name = "「" + name + "」"
			// The space that set the id off from Japanese is not needed
			// next to a bracket.
			if t, ok := strings.CutSuffix(before, " "); ok && endsWide(t) {
				before = t
			}
		}
		b.WriteString(before)
		b.WriteString(name)
		last = m[1]
		if strings.HasPrefix(name, "「") && strings.HasPrefix(after, " ") && startsWide(after[1:]) {
			last++
		}
	}
	b.WriteString(text[last:])
	return b.String()
}

func endsWide(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r != utf8.RuneError && r >= utf8.RuneSelf
}

func startsWide(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r != utf8.RuneError && r >= utf8.RuneSelf
}
