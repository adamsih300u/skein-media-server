package hwenc

import (
	"regexp"
	"strings"
)

// address is ffmpeg's "[name @ 0x55d0c8]" prefix. The address changes on every
// run and says nothing about the cause.
var address = regexp.MustCompile(`^\[[^\]@]*@ 0x[0-9a-fA-F]+\]\s*`)

// cleanDetail removes the address prefix from one ffmpeg line.
func cleanDetail(line string) string {
	return strings.TrimSpace(address.ReplaceAllString(line, ""))
}

// Explain returns the failure line and its short reason. A report from a
// worker that predates Reason carries only the raw line, so both are derived
// from Detail when Reason is empty.
func (r Result) Explain() (detail, reason string) {
	if r.Detail == "" {
		return "", r.Reason
	}
	detail = cleanDetail(r.Detail)
	if r.Reason != "" {
		return detail, r.Reason
	}
	return detail, reasonFor(detail)
}

// reasons maps a known ffmpeg message to the short cause the admin reads.
// The first match wins.
var reasons = []struct{ contains, reason string }{
	{"Failed to initialise VAAPI connection", "no VAAPI device"},
	{"Could not find a valid device", "no device"},
	{"Cannot open device", "no device"},
	{"No usable encoding entrypoint", "driver has no encoder for this profile"},
	{"Cannot load libcuda", "no NVIDIA driver"},
	{"Cannot load nvcuvid", "no NVIDIA driver"},
	{"Unknown encoder", "not in this build"},
	{"Operation not permitted", "no permission to use the device"},
	{"Permission denied", "no permission to use the device"},
}

const maxReason = 60

// reasonFor returns a short cause for a cleaned ffmpeg line. An unknown line
// is cut to one short phrase.
func reasonFor(detail string) string {
	for _, r := range reasons {
		if strings.Contains(detail, r.contains) {
			return r.reason
		}
	}
	if len(detail) > maxReason {
		return strings.TrimSpace(detail[:maxReason]) + "…"
	}
	return detail
}
