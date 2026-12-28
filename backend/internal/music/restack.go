package music

import "fmt"

// Stack asks for a progression's chords as triads or as seventh chords
// instead of as they are written (ADR-0080).
type Stack string

// The stacks a request may ask for; the zero value plays what is written.
const (
	StackTriads   Stack = "triads"
	StackSevenths Stack = "sevenths"
)

// FromProgressionStacked is FromProgressionIn with the chords restacked:
// the timeline records the stack and, on each chord it changed, the label
// as written, so that a later request can ask for another stack, or for
// what was written, from the same progression. An empty stack plays what
// is written and records nothing.
func FromProgressionStacked(ts TimeSignature, key Key, prog Progression, tempoBPM float64, stack Stack) (Timeline, error) {
	if stack == "" {
		return FromProgressionIn(ts, key, prog, tempoBPM)
	}
	if stack != StackTriads && stack != StackSevenths {
		return Timeline{}, fmt.Errorf("music: stack must be %q or %q, got %q", StackTriads, StackSevenths, stack)
	}
	tl, err := FromProgressionIn(ts, key, Restack(key, prog, stack == StackSevenths), tempoBPM)
	if err != nil {
		return Timeline{}, err
	}
	tl.Stack = stack
	for i := range tl.Harmony { // one chord a step
		if _, written, _, err := stepChord(key, prog[i]); err == nil && written != tl.Harmony[i].RomanNumeral {
			tl.Harmony[i].Written = written
		}
	}
	return tl, nil
}

// Restack renders the same progression as triads or as seventh chords
// (#548, ADR-0080): each chord stays on its degree and keeps its bass,
// length and push, and only the seventh comes or goes, so that the two can
// be heard side by side.
//
//   - A chord of the key takes the key's own seventh (I becomes Imaj7, V
//     becomes V7), in a mode as well.
//   - A secondary dominant keeps its target (V/vi and V7/vi).
//   - A chord borrowed from the parallel key takes that key's seventh (iv
//     becomes iv7, ♭VII becomes ♭VII7).
//   - The minor key's major V becomes V7, and a suspended V becomes V7sus4.
//   - A tritone substitute and a passing diminished seventh are their
//     sevenths, and a power chord or a sus2 has no third to stack on: they
//     stay as written.
//
// A chord whose other form the engine does not read as a label stays as
// written too, so every step of the result is one a request could name.
func Restack(key Key, prog Progression, sevenths bool) Progression {
	out := make(Progression, len(prog))
	for i, s := range prog {
		out[i] = s
		t, ok := restacked(key, s, sevenths)
		if !ok {
			continue
		}
		chord, numeral, _, err := stepChord(key, t)
		if err != nil {
			continue
		}
		read, err := StepFromLabel(key, numeral, s.Beats)
		if err != nil {
			continue
		}
		if again, _, _, err := stepChord(key, read); err != nil || again != chord {
			continue
		}
		read.Push = s.Push
		out[i] = read
	}
	return out
}

// restacked is the step with or without its seventh, before it is checked
// to read back; false when the step has no other form.
func restacked(key Key, s Step, sevenths bool) (Step, bool) {
	if s.Substitute || s.LeadingTone {
		return s, false
	}
	t := s
	t.Seventh = sevenths
	if s.Quality == nil {
		return t, true // the key's own chord, or a secondary dominant
	}
	q, ok := otherForm(key, s, sevenths)
	if !ok {
		return s, false
	}
	t.Quality = &q
	return t, true
}

// otherForm is the quality a step with a written quality takes with or
// without a seventh.
func otherForm(key Key, s Step, sevenths bool) (ChordQuality, bool) {
	if s.Borrowed {
		// The parallel key's own chord on that degree, with or without its seventh.
		parallel := Key{Tonic: key.Tonic, Mode: Minor}
		if key.Mode != Major {
			parallel.Mode = Major
		}
		chord, err := parallel.Diatonic(s.Degree, sevenths)
		if err != nil {
			return 0, false
		}
		return chord.Quality, true
	}
	if !sevenths {
		q, ok := withoutSeventh[*s.Quality]
		return q, ok
	}
	if s.Degree != 5 || s.Accidental != 0 {
		return 0, false
	}
	q, ok := seventhOnFive[*s.Quality]
	return q, ok
}

// withoutSeventh is a seventh chord without its seventh (or its sixth).
var withoutSeventh = map[ChordQuality]ChordQuality{
	Major7:          MajorTriad,
	Minor7:          MinorTriad,
	Dominant7:       MajorTriad,
	HalfDiminished7: DiminishedTriad,
	MinorSixth:      MinorTriad,
	Dominant7Sus4:   Sus4,
}

// seventhOnFive is the seventh a written chord on V takes: the dominant
// seventh, suspended when the chord is.
var seventhOnFive = map[ChordQuality]ChordQuality{
	MajorTriad: Dominant7,
	Sus4:       Dominant7Sus4,
}
