package jellyfin

import (
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/markers"
)

func TestSegmentsMapIntroAndCredits(t *testing.T) {
	id := uuid.New()
	found := markerjobs.Found{
		Intro:   &markers.Span{StartMs: 30_000, EndMs: 75_000},
		Credits: &markers.Span{StartMs: 2_280_000, EndMs: 2_400_000},
	}
	all := segmentsOf(id, found, nil)
	if len(all) != 2 || all[0].Type != "Intro" || all[0].StartTicks != 300_000_000 || all[1].Type != "Outro" || all[1].EndTicks != 24_000_000_000 {
		t.Fatalf("segments %+v", all)
	}
	if all[0].ID == all[1].ID || all[0].ID != segmentsOf(id, found, nil)[0].ID {
		t.Fatal("ids must differ per segment and stay the same between calls")
	}
	if only := segmentsOf(id, found, []string{"Outro"}); len(only) != 1 || only[0].Type != "Outro" {
		t.Fatalf("filtered %+v", only)
	}
	if none := segmentsOf(id, markerjobs.Found{}, nil); none == nil || len(none) != 0 {
		t.Fatalf("no markers must give an empty list, got %#v", none)
	}
}
