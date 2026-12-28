package pattern

import (
	"testing"

	"github.com/hassaku63/middy/backend/internal/music"
)

func TestTheBassLineIsMarked(t *testing.T) {
	key := music.Key{Tonic: music.C, Mode: music.Major}
	tl, err := music.FromProgression(key, music.Progression{{Degree: 1, Beats: 4}, {Degree: 5, Beats: 4}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		accompaniment string
		marked        bool
	}{
		{"soul-walk", true}, // a walking bass
		{"ballad", true},    // bass hits under the chords
		{"block", false},    // chords only
		{"arpeggio", false}, // the voicing's own tones
	}
	for _, tt := range tests {
		t.Run(tt.accompaniment, func(t *testing.T) {
			got, err := Render(tl, Choice{Accompaniment: tt.accompaniment})
			if err != nil {
				t.Fatal(err)
			}
			lowest := map[music.Tick]music.NoteEvent{}
			marked := false
			for _, n := range got.Tracks[0].Notes {
				marked = marked || n.Bass
				if low, ok := lowest[n.Start]; !ok || n.Pitch < low.Pitch {
					lowest[n.Start] = n
				}
			}
			if marked != tt.marked {
				t.Fatalf("marked = %v, want %v", marked, tt.marked)
			}
			for _, n := range got.Tracks[0].Notes {
				if n.Bass && lowest[n.Start] != n {
					t.Errorf("%+v is marked but is not the lowest note at its start", n)
				}
			}
		})
	}
}
