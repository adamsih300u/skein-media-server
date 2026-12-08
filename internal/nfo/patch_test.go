package nfo

import (
	"errors"
	"strings"
	"testing"
)

const before = `<?xml version="1.0" encoding="utf-8"?>
<movie>
  <title>Old</title>
  <outline>short</outline>
  <fileinfo><streamdetails/></fileinfo>
  <tag>a</tag>
</movie>
`

func TestPatchKeepsWhatItDoesNotChange(t *testing.T) {
	out, err := Patch([]byte(before), nil, []Change{
		{Field: Title, Values: []string{"Tom & Jerry"}},
		{Field: Plot, Values: []string{"new"}},
		{Field: Tag, Values: []string{"kids", "xmas"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := Parse(strings.NewReader(string(out))).Meta
	if got.Title != "Tom & Jerry" || got.Overview != "new" || len(got.Tags) != 2 {
		t.Fatalf("parsed %+v from %s", got, out)
	}
	if !strings.Contains(string(out), "<fileinfo><streamdetails/></fileinfo>") || strings.Contains(string(out), "outline") {
		t.Fatalf("unexpected: %s", out)
	}
}

func TestPatchRestoresTheOriginal(t *testing.T) {
	edited, err := Patch([]byte(before), nil, []Change{{Field: Title, Values: []string{"Mine"}}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Patch(edited, []byte(before), []Change{{Field: Title, Restore: true}})
	if err != nil {
		t.Fatal(err)
	}
	if got := Parse(strings.NewReader(string(out))).Meta.Title; got != "Old" {
		t.Fatalf("title = %q", got)
	}
}

func TestPatchStartsAFileAndRefusesJunk(t *testing.T) {
	out, err := Patch(nil, nil, []Change{{Field: Title, Values: []string{"A"}, IfMissing: true}})
	if err != nil || !strings.Contains(string(out), "<movie>\n  <title>A</title>\n</movie>") {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := Patch([]byte("https://example.com/title"), nil, nil); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("err = %v", err)
	}
}
