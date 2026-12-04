package media

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestOptionsDefaultsFillMissingKeys(t *testing.T) {
	var o LibraryOptions
	if err := json.Unmarshal([]byte(`{"image_store":"media"}`), &o); err != nil {
		t.Fatal(err)
	}
	if !o.PreferLocalArt || !o.FetchMissingArt || !o.ReadNFO || o.Language != "en" || len(o.Providers) != 2 || o.ImageStore != StoreMedia {
		t.Fatalf("defaults not applied: %+v", o)
	}
	if err := json.Unmarshal([]byte(`{}`), &o); err != nil || o.ImageStore != StoreCentral {
		t.Fatalf("empty: %+v %v", o, err)
	}
}

func TestPatchRejectsUnknownKeysAndValidates(t *testing.T) {
	if _, err := DecodeOptionsPatch([]byte(`{"preferLocalArt":false,"bogus":1}`)); !errors.Is(err, ErrBadOptions) {
		t.Fatalf("unknown key accepted: %v", err)
	}
	p, err := DecodeOptionsPatch([]byte(`{"preferLocalArt":false,"providers":["fanarttv"]}`))
	if err != nil {
		t.Fatal(err)
	}
	o := p.Apply(DefaultLibraryOptions())
	if o.PreferLocalArt || len(o.Providers) != 1 || !o.FetchMissingArt {
		t.Fatalf("apply: %+v", o)
	}
	bad := []LibraryOptions{
		{ImageStore: "nas", Language: "en"},
		{ImageStore: StoreCentral, Language: "en", Providers: []ImageSource{"imdb"}},
		{ImageStore: StoreCentral, Language: "en", Providers: []ImageSource{SourceTMDB, SourceTMDB}},
		{ImageStore: StoreCentral, Language: "english"},
	}
	for _, b := range bad {
		if !errors.Is(b.Validate(), ErrBadOptions) {
			t.Errorf("accepted %+v", b)
		}
	}
	if err := DefaultLibraryOptions().Validate(); err != nil {
		t.Fatal(err)
	}
}
