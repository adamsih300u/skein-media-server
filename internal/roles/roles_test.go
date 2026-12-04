package roles

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in      string
		want    []string
		wantErr bool
	}{
		{in: "all", want: []string{"catalog", "scanner", "transcode", "api"}},
		{in: "api,scanner", want: []string{"scanner", "api"}},
		{in: " API , api ", want: []string{"api"}},
		{in: "api,all", want: []string{"catalog", "scanner", "transcode", "api"}},
		{in: "", wantErr: true},
		{in: "api,bogus", wantErr: true},
	}
	for _, tc := range cases {
		got, err := Parse(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Parse(%q): want error, got %v", tc.in, got.Strings())
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q): %v", tc.in, err)
			continue
		}
		if !slices.Equal(got.Strings(), tc.want) {
			t.Errorf("Parse(%q) = %v, want %v", tc.in, got.Strings(), tc.want)
		}
	}
}
