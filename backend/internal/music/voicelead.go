package music

import "slices"

// The range the led chords keep their lowest tone in (C4..B4, where the
// first chord's root position already lies), so a long progression does
// not drift up or down the keyboard (BL-086), and the bass in octave 3 (a
// slash chord's, a pattern's) stays under the chord.
const (
	leadLow  Pitch = 60
	leadHigh Pitch = 71
)

// LeadVoicings voices each chord from the one before with the least
// movement (BL-086): the first chord is the close root position at
// ChordOctave, and each next one is the inversion, kept within
// leadLow..leadHigh, whose voices move least. Ties keep the lowest tone
// nearer middle C.
func LeadVoicings(chords []Chord) [][]Pitch {
	out := make([][]Pitch, len(chords))
	for i, ch := range chords {
		close := ch.Voicing(ChordOctave)
		if i == 0 {
			out[i] = close
			continue
		}
		prev := out[i-1]
		best, bestCost := close, -1
		for _, v := range inversions(close) {
			c := movement(prev, v)
			if bestCost < 0 || c < bestCost || (c == bestCost && dist(v[0], 60) < dist(best[0], 60)) {
				best, bestCost = v, c
			}
		}
		out[i] = best
	}
	return out
}

// inversions lists the chord's close voicings on each of its tones, with
// the lowest tone in leadLow..leadHigh.
func inversions(close []Pitch) [][]Pitch {
	var out [][]Pitch
	for k := range close {
		pcs := append(slices.Clone(close[k:]), close[:k]...)
		for low := leadLow; low <= leadHigh; low++ {
			if (int(low)-int(pcs[0]))%12 != 0 {
				continue
			}
			v := []Pitch{low}
			for _, p := range pcs[1:] {
				next := v[len(v)-1] + 1
				for (int(next)-int(p))%12 != 0 {
					next++
				}
				v = append(v, next)
			}
			out = append(out, v)
		}
	}
	return out
}

// movement is how far the voices travel from a to b: voice by voice when
// the chords have as many tones, else each new tone from its nearest old one.
func movement(a, b []Pitch) int {
	total := 0
	if len(a) == len(b) {
		for i := range a {
			total += dist(a[i], b[i])
		}
		return total
	}
	for _, p := range b {
		nearest := -1
		for _, q := range a {
			if d := dist(p, q); nearest < 0 || d < nearest {
				nearest = d
			}
		}
		total += nearest
	}
	return total
}

func dist(a, b Pitch) int { return abs(int(a) - int(b)) }

// VoiceMove is one tone of a chord seen from the chord before it (#548,
// ADR-0079): where the voice came from and where it went. From is nil for
// a tone that enters (the chord before had fewer tones), To for one that
// leaves.
type VoiceMove struct {
	From *Pitch `json:"from,omitempty"`
	To   *Pitch `json:"to,omitempty"`
}

// MoveKind is how far a voice moves: not at all, by step (a semitone or a
// whole tone) or by leap (three semitones or more), or that it enters or
// leaves.
type MoveKind string

// The kinds of a VoiceMove.
const (
	MoveKept      MoveKind = "kept"
	MoveSemitone  MoveKind = "semitone"
	MoveWholeTone MoveKind = "wholeTone"
	MoveLeap      MoveKind = "leap"
	MoveEnters    MoveKind = "enters"
	MoveLeaves    MoveKind = "leaves"
)

// Semitones is how far the voice moves, up positive; 0 for a tone that
// stays, enters or leaves.
func (m VoiceMove) Semitones() int {
	if m.From == nil || m.To == nil {
		return 0
	}
	return int(*m.To) - int(*m.From)
}

// Kind classifies the move.
func (m VoiceMove) Kind() MoveKind {
	switch {
	case m.From == nil:
		return MoveEnters
	case m.To == nil:
		return MoveLeaves
	}
	switch abs(m.Semitones()) {
	case 0:
		return MoveKept
	case 1:
		return MoveSemitone
	case 2:
		return MoveWholeTone
	}
	return MoveLeap
}

// LeadMoves pairs the tones of two voicings, lowest first, as voices
// (ADR-0079). With as many tones in both, the voices go in order: the
// lowest to the lowest. With more tones on one side, the tones left over
// are the ones whose leaving out makes the rest move least; they enter or
// leave. The moves come back in the order of their tones, low to high.
func LeadMoves(prev, next []Pitch) []VoiceMove {
	small, large := prev, next
	if len(prev) > len(next) {
		small, large = next, prev
	}
	keep := leastMoving(small, large)
	moves := make([]VoiceMove, 0, len(large))
	k := 0
	for i := range large {
		p := large[i]
		var m VoiceMove
		switch {
		case k < len(keep) && keep[k] == i:
			q := small[k]
			k++
			m = VoiceMove{From: &q, To: &p}
			if len(prev) > len(next) {
				m = VoiceMove{From: &p, To: &q}
			}
		case len(prev) > len(next):
			m = VoiceMove{From: &p}
		default:
			m = VoiceMove{To: &p}
		}
		moves = append(moves, m)
	}
	return moves
}

// leastMoving picks, in order, the tones of large that the tones of small
// pair with for the least movement in all: their indexes in large. The
// first such choice wins a tie.
func leastMoving(small, large []Pitch) []int {
	var best []int
	bestCost := -1
	var try func(from int, picked []int, cost int)
	try = func(from int, picked []int, cost int) {
		if len(picked) == len(small) {
			if bestCost < 0 || cost < bestCost {
				best, bestCost = slices.Clone(picked), cost
			}
			return
		}
		for i := from; i <= len(large)-(len(small)-len(picked)); i++ {
			try(i+1, append(picked, i), cost+dist(small[len(picked)], large[i]))
		}
	}
	try(0, nil, 0)
	return best
}
