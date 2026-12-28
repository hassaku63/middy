package ideas

import (
	"regexp"
	"strings"

	"github.com/hassaku63/middy/backend/internal/music"
)

// Chord names that are never played (ADR-0087): the text says "E7" where
// A7 sounds. Like the other claim checks (ADR-0034), it reads only what is
// plainly a claim about this progression and skips the rest; the
// independent reviewer of the evaluation covers what it cannot read.

// writtenChord matches a chord symbol: root, accidental, quality suffix and an
// optional slash bass. The suffixes are tried longest first.
var writtenChord = regexp.MustCompile(`([A-G])(♭|♯|b|#)?(maj7|maj9|mM7|M7|m7b5|m7♭5|ø7|ø|m6|m7|m9|m|°7|dim7|°|dim|aug|\+|7sus4|sus4|sus2|add9|69|6|7|9|11|13|5)?(?:/([A-G])(♭|♯|b|#)?)?`)

// keyWord follows a key name ("A minor", "E♭ メジャー"), which is not a chord.
var keyWord = regexp.MustCompile(`^\s*(major|minor|メジャー|マイナー|調|キー|スケール|dorian|ドリアン|mixolydian|ミクソリディアン|phrygian|フリジアン)`)

// runSep joins the names of a run, "Am–G–F–E" or "C → G".
var runSep = regexp.MustCompile(`^\s*(–|—|-|→|⇒|・|、)\s*$`)

// nameHedges mark a sentence that names a chord without claiming it sounds:
// a contrast, a substitution, another song or a supposition; or one that
// names notes, not chords (a bass line "A→G#→G").
var nameHedges = []string{"平行調", "転調", "低音", "バス", "メロディ", "旋律", "ではなく", "でなく", "ではない", "代わり", "置き換え", "本来", "原曲", "なら", "例えば", "ベース", "ライン", "音階"}

type nameMatch struct {
	text        string
	start, end  int
	root        music.PitchClass
	class       string
	bass        *music.PitchClass
	bare        bool // a letter alone, "E": a chord only inside a run
	followedKey bool
}

// unplayedNames returns the chord names of a sentence that no chord of the
// harmony plays, once each, in the order they appear.
func unplayedNames(sentence string, harmony []music.HarmonyEvent) []string {
	if hedgedName(sentence) {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range claimedNames(sentence) {
		if !seen[m.text] && !plays(harmony, m) && !playsBoth(harmony, m) {
			seen[m.text] = true
			out = append(out, m.text)
		}
	}
	return out
}

func hedgedName(sentence string) bool {
	for _, h := range nameHedges {
		if strings.Contains(sentence, h) {
			return true
		}
	}
	return false
}

// claimedNames finds the chord names of a sentence that read as chords:
// not inside an ASCII word ("BPM"), not a key name, and, for a name with no
// suffix ("E", or "C#", which is often a note: a leading tone), only next
// to another name in a run.
func claimedNames(sentence string) []nameMatch {
	var all []nameMatch
	for _, loc := range writtenChord.FindAllStringSubmatchIndex(sentence, -1) {
		start, end := loc[0], loc[1]
		if start > 0 && isAlnum(sentence[start-1]) || end < len(sentence) && isAlnum(sentence[end]) {
			continue
		}
		m := nameMatch{text: sentence[start:end], start: start, end: end}
		m.root = namedRoot(sentence[loc[2]:loc[3]], group(sentence, loc, 2))
		suffix := group(sentence, loc, 3)
		m.class = qualityClass(suffix)
		m.bare = suffix == "" && loc[8] < 0
		if loc[8] >= 0 {
			b := namedRoot(sentence[loc[8]:loc[9]], group(sentence, loc, 5))
			m.bass = &b
		}
		m.followedKey = keyWord.MatchString(sentence[end:])
		all = append(all, m)
	}
	var out []nameMatch
	for i, m := range all {
		if m.followedKey {
			continue
		}
		if m.bare && !inRun(sentence, all, i) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// inRun reports a name joined to the name before or after it by a run's
// separator.
func inRun(sentence string, all []nameMatch, i int) bool {
	if i > 0 && runSep.MatchString(sentence[all[i-1].end:all[i].start]) {
		return true
	}
	return i+1 < len(all) && runSep.MatchString(sentence[all[i].end:all[i+1].start])
}

func group(s string, loc []int, n int) string {
	if loc[2*n] < 0 {
		return ""
	}
	return s[loc[2*n]:loc[2*n+1]]
}

// qualityClass groups a written suffix by the kind of chord it names, so
// "Fmaj9" for a sounding Fmaj7 is no mismatch, but "E" for Em is.
func qualityClass(suffix string) string {
	switch suffix {
	case "m", "m6", "m7", "m9", "mM7":
		return "minor"
	case "°", "dim":
		return "dim"
	case "°7", "dim7":
		return "dim7"
	case "ø", "ø7", "m7b5", "m7♭5":
		return "half-dim"
	case "7", "9", "11", "13":
		return "dominant"
	case "sus4", "sus2", "7sus4":
		return "sus"
	case "aug", "+":
		return "aug"
	case "5":
		return "power"
	}
	return "major" // "", maj7, M7, maj9, 6, 69, add9
}

// engineClass is qualityClass for the chords the engine plays.
func engineClass(q music.ChordQuality) string {
	switch q {
	case music.MinorTriad, music.Minor7, music.MinorSixth:
		return "minor"
	case music.DiminishedTriad:
		return "dim"
	case music.Diminished7:
		return "dim7"
	case music.HalfDiminished7:
		return "half-dim"
	case music.Dominant7:
		return "dominant"
	case music.Sus4, music.Dominant7Sus4, music.Sus2:
		return "sus"
	case music.AugmentedTriad:
		return "aug"
	case music.Power:
		return "power"
	case music.MajorTriad, music.Major7:
		return "major"
	}
	return "major"
}

// plays reports a chord of the harmony on the name's root, of its kind
// (a plain major name also covers a dominant seventh, as "G" is often said
// for G7) and, for a slash name, over its bass.
func plays(harmony []music.HarmonyEvent, m nameMatch) bool {
	for _, h := range harmony {
		if h.Chord.Root != m.root {
			continue
		}
		class := engineClass(h.Chord.Quality)
		if class != m.class && (m.class != "major" || class != "dominant") {
			continue
		}
		if m.bass != nil {
			bass := h.Chord.Root
			if h.Bass != nil {
				bass = *h.Bass
			}
			if bass != *m.bass {
				continue
			}
		}
		return true
	}
	return false
}

// playsBoth reads "C/G" as two names when each is a chord that plays, as in
// "V–V/V（C/G）".
func playsBoth(harmony []music.HarmonyEvent, m nameMatch) bool {
	if m.bass == nil {
		return false
	}
	first, second := m, m
	first.bass, second.bass = nil, nil
	second.root, second.class = *m.bass, "major"
	return plays(harmony, first) && plays(harmony, second)
}
