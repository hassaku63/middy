package music

import (
	"fmt"
	"strings"
)

// LeadText says in a sentence or two how a chord's tones follow from the
// chord before (#548, ADR-0079): which stay, which step and where to,
// which leap, which enter and which leave. The names are spelled as the
// key spells them.
func LeadText(key Key, moves []VoiceMove) string {
	name := func(p *Pitch) string { return key.PitchClassName(p.Class()) }
	var kept, steps, leaps, enters, leaves []string
	for _, m := range moves {
		switch m.Kind() {
		case MoveKept:
			kept = append(kept, name(m.To))
		case MoveSemitone:
			steps = append(steps, fmt.Sprintf("%s は半音%sの %s へ", name(m.From), upOrDown(m), name(m.To)))
		case MoveWholeTone:
			steps = append(steps, fmt.Sprintf("%s は全音%sの %s へ", name(m.From), upOrDown(m), name(m.To)))
		case MoveLeap:
			leaps = append(leaps, fmt.Sprintf("%s は %d 半音%sの %s へ跳ぶ", name(m.From), abs(m.Semitones()), upOrDown(m), name(m.To)))
		case MoveEnters:
			enters = append(enters, name(m.To))
		case MoveLeaves:
			leaves = append(leaves, name(m.From))
		}
	}
	if len(kept) == len(moves) {
		return "どの音も動かない。"
	}
	var b strings.Builder
	sentence := func(parts []string, sep, tail string) {
		if len(parts) > 0 {
			b.WriteString(strings.Join(parts, sep) + tail)
		}
	}
	sentence(kept, "・", " はそのまま。")
	sentence(steps, "、", "。")
	sentence(leaps, "、", "。")
	sentence(enters, "・", " が加わる。")
	sentence(leaves, "・", " はなくなる。")
	return b.String()
}

func upOrDown(m VoiceMove) string {
	if m.Semitones() > 0 {
		return "上"
	}
	return "下"
}

// voicedTones is a chord's voicing for the timeline: each tone with its
// name and, when moves says how the chord follows the one before, where
// its voice came from.
func voicedTones(key Key, voicing []Pitch, moves []VoiceMove) []VoicedTone {
	out := make([]VoicedTone, len(voicing))
	for i, p := range voicing {
		out[i] = VoicedTone{Pitch: p, Name: key.PitchClassName(p.Class())}
	}
	k := 0
	for _, m := range moves {
		if m.To == nil {
			continue // left with the chord before
		}
		out[k].From, out[k].Move = m.From, m.Kind()
		k++
	}
	return out
}
