package ideas

import (
	"testing"

	"github.com/hassaku63/middy/backend/internal/intent"
	"github.com/hassaku63/middy/backend/internal/music"
)

func TestTheWordsFollowTheScreensNotation(t *testing.T) {
	// An E♭ major candidate: the screen spells Eb, Ab and Bb.
	eb := Candidate{
		Candidate: intent.Candidate{Style: "rnb", Accompaniment: "rnb-16", Drums: "rnb", Feel: "swing-16"},
		Timeline: music.Timeline{Harmony: []music.HarmonyEvent{
			{Symbol: "Abmaj7"}, {Symbol: "Gm7"}, {Symbol: "Bb7/D"}, {Symbol: "Cb7"},
		}},
	}
	eb.Key = music.Key{Tonic: music.Ds, Mode: music.Major}

	tests := []struct{ name, in, want string }{
		{"key name", "D# メジャーの進行", "Eb メジャーの進行"},
		{"chord names", "IVmaj7（G#maj7）から V7（A#7）へ", "IVmaj7（Abmaj7）から V7（Bb7）へ"},
		{"enharmonic without accidental", "裏コード subV7/I（B7）", "裏コード subV7/I（Cb7）"},
		{"already spelled", "A♭maj7 と B♭7", "A♭maj7 と B♭7"},
		{"flat numeral", "bVImaj7 と bVII、subV7/V", "♭VImaj7 と ♭VII、subV7/V"},
		{"hyphenated id", "テンポ 72 の rnb-16 の伴奏", "テンポ 72 の「ゆったりした R&B」の伴奏"},
		{"id already bracketed", "「rnb-16」の伴奏", "「ゆったりした R&B」の伴奏"},
		{"chosen one-word id", "rnb のドラム", "「R&B」のドラム"},
		{"one-word id that was not chosen", "ballad のように", "ballad のように"},
		{"bare letters stay", "Aメロと D# の音、J-pop、R&B", "Aメロと D# の音、J-pop、R&B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := eb
			c.Reason = tt.in
			got := asShown(Result{Candidates: []Candidate{c}}).Candidates[0].Reason
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPitchSpelledTwoWaysIsLeftAlone(t *testing.T) {
	gb := Candidate{Timeline: music.Timeline{Harmony: []music.HarmonyEvent{{Symbol: "Gbmaj7"}}}}
	gb.Key = music.Key{Tonic: music.As, Mode: music.Major}
	fs := Candidate{Timeline: music.Timeline{Harmony: []music.HarmonyEvent{{Symbol: "F#m7"}}}}
	fs.Key = music.Key{Tonic: music.A, Mode: music.Major}
	res := Result{Reply: "F#maj7 の色", Candidates: []Candidate{gb, fs}}
	if got := asShown(res).Reply; got != res.Reply {
		t.Errorf("reply = %q, want it unchanged", got)
	}
}
