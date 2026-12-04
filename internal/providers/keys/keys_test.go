package keys

import "testing"

func TestResolveOrder(t *testing.T) {
	cases := []struct {
		env, builtin string
		want         Source
		value        string
	}{
		{"e", "b", SourceEnv, "e"},
		{"", "b", SourceBuiltin, "b"},
		{"", "", SourceNone, ""},
	}
	for _, c := range cases {
		k := Resolve(c.env, c.builtin)
		if k.Source != c.want || k.Value != c.value || k.Enabled() != (c.value != "") {
			t.Errorf("Resolve(%q,%q) = %+v", c.env, c.builtin, k)
		}
	}
}

func TestLoadUsesBuiltinsAndEnv(t *testing.T) {
	old := builtinTMDB
	builtinTMDB = "built-in"
	defer func() { builtinTMDB = old }()
	env := map[string]string{EnvFanart: "mine", EnvFanartClient: "personal"}
	s := Load(func(k string) string { return env[k] })
	if s.TMDB.Source != SourceBuiltin || s.Fanart.Source != SourceEnv || s.FanartClient != "personal" {
		t.Fatalf("got %+v", s)
	}
	st := s.Statuses()
	if !st[0].Enabled || st[1].PersonalKey == nil || !*st[1].PersonalKey {
		t.Fatalf("statuses %+v", st)
	}
	if len(s.Secrets()) != 3 {
		t.Fatalf("secrets %d", len(s.Secrets()))
	}
}
