package hwenc

import "testing"

func TestReasonFor(t *testing.T) {
	cases := []struct{ line, detail, reason string }{
		{
			"[h264_v4l2m2m @ 0xaaaaf6bf1720] Could not find a valid device",
			"Could not find a valid device", "no device",
		},
		{
			"[VAAPI @ 0xaaaadcc14c50] Failed to initialise VAAPI connection: -1 (unknown libva error).",
			"Failed to initialise VAAPI connection: -1 (unknown libva error).", "no VAAPI device",
		},
		{"Cannot open device", "Cannot open device", "no device"},
		{"Something odd happened", "Something odd happened", "Something odd happened"},
	}
	for _, c := range cases {
		d := cleanDetail(c.line)
		if d != c.detail {
			t.Errorf("cleanDetail(%q) = %q, want %q", c.line, d, c.detail)
		}
		if r := reasonFor(d); r != c.reason {
			t.Errorf("reasonFor(%q) = %q, want %q", d, r, c.reason)
		}
	}
}

func TestExplainOldWorker(t *testing.T) {
	r := Result{Status: Failed, Detail: "[h264_v4l2m2m @ 0xaaaaf6bf1720] Could not find a valid device"}
	d, why := r.Explain()
	if d != "Could not find a valid device" || why != "no device" {
		t.Errorf("Explain() = %q, %q", d, why)
	}
}

func TestReasonForLongLine(t *testing.T) {
	long := "x"
	for len(long) < 200 {
		long += "abcdefghij"
	}
	if r := reasonFor(long); len([]rune(r)) > maxReason+1 {
		t.Errorf("reason is %d characters, want at most %d", len([]rune(r)), maxReason+1)
	}
}
