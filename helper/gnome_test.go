package helper

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestRenderGnome(t *testing.T) {
	svg := string(renderGnome(99.6, 75))
	if err := xml.Unmarshal([]byte(svg), new(struct{})); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`>CPU<`, `fill="#ff5555">100%<`, `>|<`, `>RAM<`, `fill="#ffb84c">75%<`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("missing %q in %s", want, svg)
		}
	}
	if strings.Contains(svg, ">S<") {
		t.Error("swap is still drawn")
	}
	if gnomeWidth*2 < gnomeHeight*3 {
		t.Error("too narrow: GNOME would squeeze it into a square")
	}
}

func TestIsGNOME(t *testing.T) {
	for in, want := range map[string]bool{
		"GNOME": true, "ubuntu:GNOME": true, "KDE": false, "": false,
	} {
		if got := IsGNOME(in); got != want {
			t.Errorf("IsGNOME(%q) = %v", in, got)
		}
	}
}
