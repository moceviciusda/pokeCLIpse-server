package pokebattle

import (
	"testing"

	"github.com/moceviciusda/pokeCLIpse-server/pkg/pokeutils"
)

func TestMatchSelection(t *testing.T) {
	bulbasaur := &Pokemon{Pokemon: pokeutils.Pokemon{Name: "Bulbasaur"}}
	pikachu := &Pokemon{Pokemon: pokeutils.Pokemon{Name: "Pikachu"}}
	options := []*Pokemon{bulbasaur, pikachu}

	tests := []struct {
		input string
		want  *Pokemon
	}{
		{"2", pikachu},
		{" 1 ", bulbasaur},
		{"pikachu", pikachu},
		{"Bulbasaur", bulbasaur},
		{"3", nil},
		{"0", nil},
		{"mew", nil},
	}
	for _, tt := range tests {
		if got := matchSelection(options, tt.input); got != tt.want {
			t.Errorf("matchSelection(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
