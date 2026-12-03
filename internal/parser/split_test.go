package parser

import (
	"reflect"
	"testing"
)

func TestSplitFields(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{
			name: "semplice",
			line: `207506,COMBAT_EVENT,DAMAGE,FIRE,1,2049`,
			want: []string{"207506", "COMBAT_EVENT", "DAMAGE", "FIRE", "1", "2049"},
		},
		{
			name: "virgola tra virgolette",
			line: `145840,ABILITY_INFO,89953,"Jesters Food: Max H, Reg MS","/esoui/art/icons/a.dds",T,T`,
			want: []string{"145840", "ABILITY_INFO", "89953", `"Jesters Food: Max H, Reg MS"`, `"/esoui/art/icons/a.dds"`, "T", "T"},
		},
		{
			name: "array annidati",
			line: `1,PLAYER_INFO,1,[1,2],[[HEAD,3,T],[NECK,4,F]],[5]`,
			want: []string{"1", "PLAYER_INFO", "1", "[1,2]", "[[HEAD,3,T],[NECK,4,F]]", "[5]"},
		},
		{
			name: "stringa vuota e campo finale vuoto",
			line: `1,X,"",`,
			want: []string{"1", "X", `""`, ""},
		},
		{
			name: "riga vuota",
			line: ``,
			want: []string{""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitFields(tt.line)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitFields(%q)\n got %q\nwant %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestUnquote(t *testing.T) {
	for in, want := range map[string]string{
		`"abc"`: "abc",
		`""`:    "",
		`abc`:   "abc",
		`"`:     `"`,
	} {
		if got := Unquote(in); got != want {
			t.Errorf("Unquote(%q) = %q, want %q", in, got, want)
		}
	}
}
