package userlook

import (
	"testing"

	"github.com/google/uuid"
)

func ids(n int) []uuid.UUID {
	out := make([]uuid.UUID, n)
	for i := range out {
		out[i] = uuid.New()
	}
	return out
}

func never(uuid.UUID) bool { return false }

func TestArrangeKeepsOrderAndAppendsNewLibraries(t *testing.T) {
	l := ids(3)
	look := Look{Libraries: []Entry{{LibraryID: l[2]}, {LibraryID: l[0], Hidden: true}}}
	got := look.Arrange(l, never)
	want := []uuid.UUID{l[2], l[0], l[1]}
	for i, s := range got {
		if s.LibraryID != want[i] {
			t.Fatalf("slot %d = %s, want %s", i, s.LibraryID, want[i])
		}
	}
	if !got[1].Hidden || got[2].Hidden {
		t.Errorf("hidden flags wrong: %+v", got)
	}
}

func TestArrangeDropsLibrariesNoLongerVisible(t *testing.T) {
	l := ids(2)
	look := Look{Libraries: []Entry{{LibraryID: uuid.New()}, {LibraryID: l[1]}}}
	got := look.Arrange(l, never)
	if len(got) != 2 || got[0].LibraryID != l[1] || got[1].LibraryID != l[0] {
		t.Errorf("got %+v", got)
	}
}

func TestArrangeRowDefaultAndChoice(t *testing.T) {
	l := ids(2)
	yes := true
	no := false
	look := Look{Libraries: []Entry{{LibraryID: l[0], HomeRow: &no}, {LibraryID: l[1], HomeRow: &yes}}}
	got := look.Arrange(l, func(uuid.UUID) bool { return true })
	if got[0].HomeRow || !got[1].HomeRow {
		t.Errorf("a choice must beat the default: %+v", got)
	}
	fresh := Look{}.Arrange(l, func(id uuid.UUID) bool { return id == l[1] })
	if fresh[0].HomeRow || !fresh[1].HomeRow {
		t.Errorf("default row ignored: %+v", fresh)
	}
}

func TestParseFallsBackToDefaults(t *testing.T) {
	if got := Parse([]byte("not json")); got.Chooser != "" || got.Theme != "" {
		t.Errorf("bad JSON gave %+v", got)
	}
	if got := Parse([]byte(`{}`)); got.Chooser != Tiles {
		t.Errorf("empty look chooser = %q, want tiles", got.Chooser)
	}
}

func TestValidate(t *testing.T) {
	ok := func(s string) bool { return s == "winter" }
	a := uuid.New()
	cases := []struct {
		name string
		in   Look
		good bool
	}{
		{"defaults", Look{Chooser: Chips}, true},
		{"known theme", Look{Chooser: Tiles, Theme: "winter"}, true},
		{"unknown theme", Look{Chooser: Tiles, Theme: "x"}, false},
		{"unknown chooser", Look{Chooser: "grid"}, false},
		{"duplicate", Look{Chooser: Tiles, Libraries: []Entry{{LibraryID: a}, {LibraryID: a}}}, false},
	}
	for _, c := range cases {
		if err := c.in.Validate(ok); (err == nil) != c.good {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

func TestCaptionsOnSurvivesStorage(t *testing.T) {
	raw, err := Look{CaptionsOn: true}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !Parse(raw).CaptionsOn {
		t.Error("captionsOn was lost")
	}
	if Parse([]byte(`{}`)).CaptionsOn {
		t.Error("captions must start off")
	}
}

func TestRecentlyAddedAllIsOffUntilChosen(t *testing.T) {
	if Parse([]byte(`{"chooser":"tiles","libraries":[{"libraryId":"` + uuid.New().String() + `","hidden":false}]}`)).RecentlyAddedAll {
		t.Error("a look saved before ADR 0067 must read as off")
	}
	if !Parse([]byte(`{"recentlyAddedAll":true}`)).RecentlyAddedAll {
		t.Error("a saved choice of on must read as on")
	}
}
