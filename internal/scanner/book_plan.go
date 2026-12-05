package scanner

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// plannedPart is one audio file of a book.
type plannedPart struct {
	file
	r    probeResult
	name string
}

// plannedChapter is a chapter placed by part index. Offsets inside the part
// are startMs and endMs; bookStartMs counts from the start of the whole book.
type plannedChapter struct {
	part        int
	title       string
	startMs     int64
	endMs       int64
	bookStartMs int64
}

// plannedBook is everything the writer needs to store one book.
type plannedBook struct {
	dir      string
	author   string
	title    string
	year     *int32
	index    *int32 // position in its first series, for sorting
	series   []media.SeriesRef
	narrator string
	info     bookDetails
	parts    []plannedPart
	chapters []plannedChapter
}

// bookDetails are the descriptive fields stored in book_info.
type bookDetails struct {
	Author, Subtitle, Publisher, Description, Language, ISBN, ASIN string
	Genres                                                         []string
}

// planBook turns one book's files, their probe results and the folder's
// metadata.json (nil if absent) into a plan. It reads nothing from disk, so
// the rules are testable. Metadata.json outranks the folder name, which
// outranks embedded tags, because the first two are what the owner curated.
func planBook(u bookUnit, results []probeResult, meta *media.BookMeta) plannedBook {
	loose := len(u.files) == 1 && u.dir == u.files[0].path
	rel := u.rel()
	folderName := ""
	if len(rel) > 0 {
		folderName = rel[len(rel)-1]
		if loose {
			folderName = strings.TrimSuffix(folderName, filepath.Ext(folderName))
		}
	}
	seriesDir := ""
	if len(rel) >= 3 {
		seriesDir = rel[len(rel)-2]
	}
	folder := media.ParseBookFolder(folderName, seriesDir)

	var tags media.BookTags
	if len(results) > 0 {
		tags = media.ParseBookTags(results[0].tags)
	}
	if meta == nil {
		meta = &media.BookMeta{}
	}

	b := plannedBook{dir: u.dir}
	b.series = planSeries(meta, tags, seriesDir, folder.Sequence)
	if len(b.series) > 0 && !strings.EqualFold(b.series[0].Name, seriesDir) {
		// The series came from tags or metadata, so the folder name may start
		// with it ("Bulldog Drummond 1 - Title"): read it again with that name.
		folder = media.ParseBookFolder(folderName, b.series[0].Name)
		b.series = planSeries(meta, tags, seriesDir, folder.Sequence)
	}
	metaTitle := meta.Title
	if metaTitle != "" && len(b.series) > 0 {
		// Curated titles often repeat the series: "Series 3 - Title (1959)".
		if t := media.ParseBookFolder(metaTitle, b.series[0].Name).Title; t != "" {
			metaTitle = t
		}
	}
	b.title = firstNonEmpty(metaTitle, folder.Title, tags.Album, tags.Title, "Unknown Book")
	b.author = firstNonEmpty(authorFolder(rel), tags.Author, firstString(meta.Authors), "Unknown Author")
	b.narrator = firstNonEmpty(strings.Join(meta.Narrators, ", "), folder.Narrator, tags.Narrator)
	b.year = firstYear(meta.Year, folder.Year, tags.Year)
	if len(b.series) > 0 {
		if v := b.series[0].SortSeq(); v != nil && *v >= 0 && *v < math.MaxInt32 {
			idx := int32(*v)
			b.index = &idx
		}
	}
	b.info = bookDetails{
		Author:      firstNonEmpty(strings.Join(meta.Authors, ", "), b.author),
		Subtitle:    meta.Subtitle,
		Publisher:   firstNonEmpty(meta.Publisher, tags.Publisher),
		Description: firstNonEmpty(meta.Description, tags.Description),
		Language:    firstNonEmpty(meta.Language, tags.Language),
		ISBN:        firstNonEmpty(meta.ISBN, tags.ISBN),
		ASIN:        firstNonEmpty(meta.ASIN, tags.ASIN),
		Genres:      pickGenres(meta.Genres, tags.Genres),
	}

	titles := partTitles(u.files, results)
	for i, f := range u.files {
		b.parts = append(b.parts, plannedPart{file: f, r: results[i], name: titles[i]})
	}
	b.chapters = planChapters(b.parts, b.title, meta.Chapters)
	return b
}

// authorFolder is the author a folder layout names: the first folder under
// the library root, when the book sits at least one level below it.
func authorFolder(rel []string) string {
	if len(rel) >= 2 {
		return rel[0]
	}
	return ""
}

// planSeries picks the series a book is in: metadata.json first, then tags,
// then the enclosing folder. A series without a sequence takes the one the
// book's folder name gave.
func planSeries(meta *media.BookMeta, tags media.BookTags, seriesDir, folderSeq string) []media.SeriesRef {
	var refs []media.SeriesRef
	switch {
	case len(meta.Series) > 0:
		refs = append(refs, meta.Series...)
	case tags.Series.Name != "":
		refs = append(refs, tags.Series)
	case seriesDir != "":
		refs = append(refs, media.SeriesRef{Name: seriesDir})
	}
	if len(refs) == 1 && refs[0].Sequence == "" {
		refs[0].Sequence = folderSeq
	}
	return refs
}

// partTitles names each file: its title tag when every file has a different
// one, otherwise a tidied file name.
func partTitles(files []file, results []probeResult) []string {
	out := make([]string, len(files))
	seen := map[string]bool{}
	distinct := true
	for i := range files {
		t := strings.TrimSpace(results[i].tags["title"])
		out[i] = t
		if t == "" || seen[strings.ToLower(t)] {
			distinct = false
		}
		seen[strings.ToLower(t)] = true
	}
	for i, f := range files {
		if !distinct {
			out[i] = cleanTitle(strings.TrimSuffix(filepath.Base(f.path), filepath.Ext(f.path)))
		}
	}
	return out
}

// planChapters lists a book's chapters. Several files: one chapter per file.
// One file: its embedded chapters, else the chapters metadata.json lists,
// else a single chapter spanning the book.
func planChapters(parts []plannedPart, title string, metaChapters []media.MetaChapter) []plannedChapter {
	var out []plannedChapter
	var offset int64
	for i, p := range parts {
		dur := int64(0)
		if p.r.durationMs != nil {
			dur = *p.r.durationMs
		}
		switch {
		case len(parts) > 1:
			out = append(out, plannedChapter{part: i, title: p.name, startMs: 0, endMs: dur, bookStartMs: offset})
		case len(p.r.chapters) > 0:
			for n, c := range p.r.chapters {
				out = append(out, plannedChapter{part: i, title: chapterTitle(c.title, n), startMs: c.startMs, endMs: c.end, bookStartMs: c.startMs})
			}
		case len(metaChapters) > 0:
			for n, c := range metaChapters {
				s, e := int64(c.Start*1000), int64(c.End*1000)
				out = append(out, plannedChapter{part: i, title: chapterTitle(c.Title, n), startMs: s, endMs: e, bookStartMs: s})
			}
		default:
			out = append(out, plannedChapter{part: i, title: title, startMs: 0, endMs: dur})
		}
		offset += dur
	}
	return out
}

func chapterTitle(t string, n int) string {
	if t = strings.TrimSpace(t); t != "" {
		return t
	}
	return "Chapter " + strconv.Itoa(n+1)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

func firstString(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func firstYear(ys ...*int32) *int32 {
	for _, y := range ys {
		if y != nil {
			return y
		}
	}
	return nil
}

func pickGenres(lists ...[]string) []string {
	for _, l := range lists {
		if len(l) > 0 {
			return l
		}
	}
	return []string{}
}
