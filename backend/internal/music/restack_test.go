package music

import (
	"slices"
	"testing"
)

// TestRestack (#548, ADR-0080): the same progression as triads or as
// seventh chords, each chord on its own degree.
func TestRestack(t *testing.T) {
	major := Key{Tonic: C, Mode: Major}
	minor := Key{Tonic: A, Mode: Minor}
	dorian := Key{Tonic: D, Mode: Dorian}
	tests := []struct {
		name     string
		key      Key
		labels   []string
		sevenths bool
		want     []string
	}{
		{"diatonic triads take the key's own sevenths", major,
			[]string{"I", "ii", "iii", "IV", "V", "vi", "vii°"}, true,
			[]string{"Imaj7", "ii7", "iii7", "IVmaj7", "V7", "vi7", "viiø7"}},
		{"sevenths go back to triads", major,
			[]string{"ii7", "V7", "Imaj7", "IVmaj7", "viiø7"}, false,
			[]string{"ii", "V", "I", "IV", "vii°"}},
		{"a secondary dominant keeps its target", major,
			[]string{"I", "V/vi", "vi", "V7/ii"}, true,
			[]string{"Imaj7", "V7/vi", "vi7", "V7/ii"}},
		{"a secondary dominant can be a triad", major,
			[]string{"V7/vi", "vi7"}, false,
			[]string{"V/vi", "vi"}},
		{"a tritone substitute and a passing diminished are their sevenths: left alone", major,
			[]string{"subV7/I", "vii°7/ii", "Imaj7"}, false,
			[]string{"subV7/I", "vii°7/ii", "I"}},
		{"the minor key's major V is the dominant seventh", minor,
			[]string{"i", "iv", "V", "VI", "VII"}, true,
			[]string{"i7", "iv7", "V7", "VImaj7", "VII7"}},
		{"and back", minor,
			[]string{"i7", "V7", "iiø7"}, false,
			[]string{"i", "V", "ii°"}},
		{"a borrowed chord takes the parallel minor's seventh", major,
			[]string{"I", "iv", "bVII", "bVI"}, true,
			[]string{"Imaj7", "iv7", "♭VII7", "♭VImaj7"}},
		{"a borrowed seventh goes back to its triad", major,
			[]string{"iv7", "ivm6", "iiø7"}, false,
			[]string{"iv", "iv", "ii°"}},
		{"a mode stacks its own sevenths", dorian,
			[]string{"i", "IV", "VII"}, true,
			[]string{"i7", "IV7", "VIImaj7"}},
		{"chords without a third to stack on stay", major,
			[]string{"I5", "Isus2", "Vsus4", "IV"}, true,
			[]string{"I5", "Isus2", "V7sus4", "IVmaj7"}},
		{"a suspended dominant loses its seventh", major,
			[]string{"V7sus4", "V7"}, false,
			[]string{"Vsus4", "V"}},
		{"a slash bass stays under the chord", major,
			[]string{"I/3", "V/7"}, true,
			[]string{"Imaj7/3", "V7/7"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog := make(Progression, len(tt.labels))
			for i, l := range tt.labels {
				s, err := StepFromLabel(tt.key, l, 4)
				if err != nil {
					t.Fatalf("%s: %v", l, err)
				}
				s.Push = PushEighth
				prog[i] = s
			}
			got := make([]string, len(prog))
			for i, s := range Restack(tt.key, prog, tt.sevenths) {
				_, numeral, _, err := stepChord(tt.key, s)
				if err != nil {
					t.Fatalf("step %d: %v", i, err)
				}
				got[i] = numeral
				if s.Beats != 4 || s.Push != PushEighth {
					t.Errorf("step %d lost its length or push: %+v", i, s)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

// TestRestackKeepsWhatItCannotName: a chord whose other form the engine
// would not read as a label is left as written.
func TestRestackKeepsWhatItCannotName(t *testing.T) {
	key := Key{Tonic: C, Mode: Major}
	for _, sevenths := range []bool{true, false} {
		for _, label := range []string{"I", "ii7", "V7/vi", "bVII", "iv", "Vsus4", "I5", "subV7/I"} {
			s, err := StepFromLabel(key, label, 2)
			if err != nil {
				t.Fatal(err)
			}
			out := Restack(key, Progression{s}, sevenths)[0]
			_, numeral, _, err := stepChord(key, out)
			if err != nil {
				t.Fatalf("%s: %v", label, err)
			}
			if _, err := StepFromLabel(key, numeral, 2); err != nil {
				t.Errorf("%s became %s, which does not read back: %v", label, numeral, err)
			}
		}
	}
}

// TestFromProgressionStacked: the timeline sounds the restacked chords and
// keeps what was written, so the next request can start from it again.
func TestFromProgressionStacked(t *testing.T) {
	key := Key{Tonic: C, Mode: Major}
	var prog Progression
	for _, l := range []string{"I", "V7", "vi", "ivm6"} {
		s, err := StepFromLabel(key, l, 4)
		if err != nil {
			t.Fatal(err)
		}
		prog = append(prog, s)
	}
	tests := []struct {
		stack   Stack
		sounds  []string
		written []string
	}{
		{"", []string{"I", "V7", "vi", "ivm6"}, []string{"", "", "", ""}},
		{StackTriads, []string{"I", "V", "vi", "iv"}, []string{"", "V7", "", "ivm6"}},
		{StackSevenths, []string{"Imaj7", "V7", "vi7", "iv7"}, []string{"I", "", "vi", "ivm6"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.stack), func(t *testing.T) {
			tl, err := FromProgressionStacked(FourFour, key, prog, 100, tt.stack)
			if err != nil {
				t.Fatal(err)
			}
			if tl.Stack != tt.stack {
				t.Errorf("stack = %q, want %q", tl.Stack, tt.stack)
			}
			var sounds, written []string
			for _, h := range tl.Harmony {
				sounds, written = append(sounds, h.RomanNumeral), append(written, h.Written)
			}
			if !slices.Equal(sounds, tt.sounds) || !slices.Equal(written, tt.written) {
				t.Errorf("sounds %v written %v\nwant   %v written %v", sounds, written, tt.sounds, tt.written)
			}
			// The number of notes a chord sounds follows its stack.
			if tt.stack == StackTriads {
				if n := len(tl.Harmony[1].Voicing); n != 3 {
					t.Errorf("V as a triad sounds %d tones, want 3", n)
				}
			}
		})
	}
	if _, err := FromProgressionStacked(FourFour, key, prog, 100, "ninths"); err == nil {
		t.Error("an unknown stack was accepted")
	}
}
