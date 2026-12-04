package db

import "testing"

// TestScopeKeyIncludesTags guards the poster cache: two users who differ only
// in tag rules must not share a key, and rule order must not matter.
func TestScopeKeyIncludesTags(t *testing.T) {
	base := Scope{AllLibraries: true}
	blocked := Scope{AllLibraries: true, BlockTags: []string{"b", "a"}}
	reordered := Scope{AllLibraries: true, BlockTags: []string{"a", "b"}}
	allowed := Scope{AllLibraries: true, AllowTags: []string{"a", "b"}}
	if base.Key() != "all" {
		t.Errorf("untagged key = %q, want the plain key kept", base.Key())
	}
	if base.Key() == blocked.Key() || blocked.Key() == allowed.Key() {
		t.Error("tag rules must change the key, and allow must differ from block")
	}
	if blocked.Key() != reordered.Key() {
		t.Error("tag order must not change the key")
	}
}
