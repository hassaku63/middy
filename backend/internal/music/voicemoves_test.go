package music

import (
	"slices"
	"testing"
)

// TestLeadMoves (#548): how each tone of a chord follows from the chord
// before, between the voicings the engine plays.
func TestLeadMoves(t *testing.T) {
	c := Key{Tonic: C, Mode: Major}
	f := Key{Tonic: F, Mode: Major}
	tests := []struct {
		name       string
		key        Key
		prev, next []Pitch
		kinds      []MoveKind
		text       string
	}{
		{
			"a common tone stays and the others step (C to F)", c,
			[]Pitch{60, 64, 67}, []Pitch{60, 65, 69},
			[]MoveKind{MoveKept, MoveSemitone, MoveWholeTone},
			"C はそのまま。E は半音上の F へ、G は全音上の A へ。",
		},
		{
			"ii7 to V7 keeps two tones and steps the other two down", c,
			[]Pitch{62, 65, 69, 72}, []Pitch{62, 65, 67, 71},
			[]MoveKind{MoveKept, MoveKept, MoveWholeTone, MoveSemitone},
			"D・F はそのまま。A は全音下の G へ、C は半音下の B へ。",
		},
		{
			"a chord with one tone more: the new tone enters", c,
			[]Pitch{60, 64, 67}, []Pitch{62, 65, 67, 71},
			[]MoveKind{MoveWholeTone, MoveSemitone, MoveKept, MoveEnters},
			"G はそのまま。C は全音上の D へ、E は半音上の F へ。B が加わる。",
		},
		{
			"a chord with one tone fewer: a tone leaves", c,
			[]Pitch{62, 65, 67, 71}, []Pitch{60, 64, 67},
			[]MoveKind{MoveWholeTone, MoveSemitone, MoveKept, MoveLeaves},
			"G はそのまま。D は全音下の C へ、F は半音下の E へ。B はなくなる。",
		},
		{
			"the same voicing again", c,
			[]Pitch{60, 64, 67}, []Pitch{60, 64, 67},
			[]MoveKind{MoveKept, MoveKept, MoveKept},
			"どの音も動かない。",
		},
		{
			"three semitones or more is a leap", c,
			[]Pitch{60, 64, 67}, []Pitch{60, 65, 72},
			[]MoveKind{MoveKept, MoveSemitone, MoveLeap},
			"C はそのまま。E は半音上の F へ。G は 5 半音上の C へ跳ぶ。",
		},
		{
			"the names are spelled as the key spells them", f,
			[]Pitch{60, 65, 69}, []Pitch{62, 65, 70},
			[]MoveKind{MoveWholeTone, MoveKept, MoveSemitone},
			"F はそのまま。C は全音上の D へ、A は半音上の Bb へ。",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			moves := LeadMoves(tt.prev, tt.next)
			kinds := make([]MoveKind, len(moves))
			for i, m := range moves {
				kinds[i] = m.Kind()
			}
			if !slices.Equal(kinds, tt.kinds) {
				t.Errorf("kinds = %v, want %v (%+v)", kinds, tt.kinds, moves)
			}
			if got := LeadText(tt.key, moves); got != tt.text {
				t.Errorf("text = %q\nwant   %q", got, tt.text)
			}
		})
	}
}

// TestLeadMovesOfTheVoicingsPlayed (#548): ii7–V7–Imaj7 as the engine
// voices it moves the guide tones by step and keeps the rest (ADR-0012,
// combination: F–C, F–B, E–B).
func TestLeadMovesOfTheVoicingsPlayed(t *testing.T) {
	key := Key{Tonic: C, Mode: Major}
	led := LeadVoicings([]Chord{
		{Root: D, Quality: Minor7},
		{Root: G, Quality: Dominant7},
		{Root: C, Quality: Major7},
	})
	want := []string{
		"D・F はそのまま。A は全音下の G へ、C は半音下の B へ。",
		"G・B はそのまま。D は全音下の C へ、F は半音下の E へ。",
	}
	for i, w := range want {
		if got := LeadText(key, LeadMoves(led[i], led[i+1])); got != w {
			t.Errorf("chord %d: %q, want %q", i+1, got, w)
		}
	}
}

// TestLeadMovesCoverEveryTone: every tone of both chords appears once.
func TestLeadMovesCoverEveryTone(t *testing.T) {
	prev, next := []Pitch{55, 62}, []Pitch{60, 64, 67, 71} // a power chord to a seventh chord
	var from, to []Pitch
	for _, m := range LeadMoves(prev, next) {
		if m.From != nil {
			from = append(from, *m.From)
		}
		if m.To != nil {
			to = append(to, *m.To)
		}
	}
	slices.Sort(from)
	slices.Sort(to)
	if !slices.Equal(from, prev) || !slices.Equal(to, next) {
		t.Errorf("from %v to %v, want %v and %v", from, to, prev, next)
	}
}

// TestProgressionSaysHowEachChordFollows (#548, ADR-0079): every chord but
// the first carries how its tones follow from the chord before.
func TestProgressionSaysHowEachChordFollows(t *testing.T) {
	key := Key{Tonic: A, Mode: Minor}
	tl, err := FromProgression(key, Progression{{Degree: 1, Beats: 4}, {Degree: 6, Beats: 4}, {Degree: 3, Beats: 4}}, 72)
	if err != nil {
		t.Fatal(err)
	}
	// Am (A C E) to F as A C F, then to C as G C E.
	want := []string{"", "A・C はそのまま。E は半音上の F へ。", "C はそのまま。A は全音下の G へ、F は半音下の E へ。"}
	for i, h := range tl.Harmony {
		if h.Lead != want[i] {
			t.Errorf("chord %d: lead = %q, want %q", i, h.Lead, want[i])
		}
	}
}

// TestProgressionCarriesItsVoicings (#548, ADR-0079): every chord carries
// the voicing the engine plays, and from the second on, where each tone
// came from.
func TestProgressionCarriesItsVoicings(t *testing.T) {
	key := Key{Tonic: F, Mode: Major}
	// F (F A C), then Bb as F Bb D, then C7 as E G Bb C: a tone enters.
	prog := Progression{{Degree: 1, Beats: 4}, {Degree: 4, Beats: 4}, {Degree: 5, Seventh: true, Beats: 4}}
	tl, err := FromProgression(key, prog, 100)
	if err != nil {
		t.Fatal(err)
	}
	type tone struct {
		name string
		from int // the pitch it came from; 0 for none
		move MoveKind
	}
	want := [][]tone{
		{{"F", 0, ""}, {"A", 0, ""}, {"C", 0, ""}},
		{{"F", 65, MoveKept}, {"Bb", 69, MoveSemitone}, {"D", 72, MoveWholeTone}},
		{{"E", 65, MoveSemitone}, {"G", 0, MoveEnters}, {"Bb", 70, MoveKept}, {"C", 74, MoveWholeTone}},
	}
	for i, h := range tl.Harmony {
		got := make([]tone, len(h.Voicing))
		for k, v := range h.Voicing {
			got[k] = tone{name: v.Name, move: v.Move}
			if v.From != nil {
				got[k].from = int(*v.From)
			}
			if k > 0 && v.Pitch <= h.Voicing[k-1].Pitch {
				t.Errorf("chord %d: the voicing is not low to high: %+v", i, h.Voicing)
			}
		}
		if !slices.Equal(got, want[i]) {
			t.Errorf("chord %d: %+v\nwant     %+v", i, got, want[i])
		}
	}
}
