package scanner

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

var (
	yearRe    = regexp.MustCompile(`(?:^|[\s._\-\(\[])((?:19|20)\d{2})(?:$|[\s._\-\)\]])`)
	junkRe    = regexp.MustCompile(`(?i)[\s._\-\[\(](?:2160p|1080p|720p|576p|480p|4k|uhd|bluray|blu-ray|bdrip|brrip|web-?dl|webrip|hdtv|dvdrip|remux|x264|x265|h\.?264|h\.?265|hevc|hdr10?|10bit|proper|repack)(?:$|[\s._\-\]\)])`)
	bracketRe = regexp.MustCompile(`\[[^\]]*\]`)
	spaceRe   = regexp.MustCompile(`\s+`)
	sxeRe     = regexp.MustCompile(`(?i)s(\d{1,3})[\s._-]*e(\d{1,4})(?:[\s._-]*-?e\d{1,4})*`)
	nxnRe     = regexp.MustCompile(`(?i)(?:^|[\s._\-])(\d{1,2})x(\d{1,3})(?:$|[\s._\-])`)
	seasonDir = regexp.MustCompile(`(?i)^(?:season|series|s)[\s._-]*(\d{1,3})$`)
)

// titleYear splits "Blade Runner 2049 (2017) 1080p" into its title and year.
// The last plausible year wins, so years inside titles are kept.
func titleYear(raw string) (string, *int32) {
	matches := yearRe.FindAllStringSubmatchIndex(raw, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		start, end := matches[i][2], matches[i][3]
		if title := cleanTitle(raw[:start]); title != "" {
			y, _ := strconv.Atoi(raw[start:end])
			y32 := int32(y)
			return title, &y32
		}
	}
	return cleanTitle(raw), nil
}

// cleanTitle drops release tags and turns dot/underscore separators into spaces.
func cleanTitle(s string) string {
	s = bracketRe.ReplaceAllString(s, " ")
	if loc := junkRe.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	if !strings.Contains(s, " ") {
		s = strings.NewReplacer(".", " ", "_", " ").Replace(s)
	} else {
		s = strings.ReplaceAll(s, "_", " ")
	}
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.Trim(s, " -.([")
}

// sortName is the shared rule for sort names.
func sortName(name string) string { return media.SortName(name) }

// sortAs prefers a file's own sort tag over the rule.
func sortAs(tag, name string) string {
	if tag != "" {
		return strings.ToLower(tag)
	}
	return sortName(name)
}

// episodeNumbers finds S01E02 or 1x02 in a file name. ok is false if neither.
func episodeNumbers(name string) (season, episode int32, rest string, ok bool) {
	if m := sxeRe.FindStringSubmatchIndex(name); m != nil {
		return atoi32(name[m[2]:m[3]]), atoi32(name[m[4]:m[5]]), name[m[1]:], true
	}
	if m := nxnRe.FindStringSubmatchIndex(name); m != nil {
		return atoi32(name[m[2]:m[3]]), atoi32(name[m[4]:m[5]]), name[m[1]:], true
	}
	return 0, 0, "", false
}

// seasonFromDir reads "Season 2", "S02" or "Specials" (season 0).
func seasonFromDir(dir string) (int32, bool) {
	if strings.EqualFold(strings.TrimSpace(dir), "specials") {
		return 0, true
	}
	if m := seasonDir.FindStringSubmatch(strings.TrimSpace(dir)); m != nil {
		return atoi32(m[1]), true
	}
	return 0, false
}

func atoi32(s string) int32 {
	n, _ := strconv.Atoi(s)
	return int32(n)
}
