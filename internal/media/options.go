package media

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// ImageStore picks where downloaded art is saved.
type ImageStore string

const (
	StoreCentral ImageStore = "central" // /config/metadata
	StoreMedia   ImageStore = "media"   // next to the media files
)

// Timed scan limits, in minutes. The default is a backstop; Sonarr and Radarr
// hooks bring new files in sooner.
const (
	DefaultScanMinutes = 360
	minScanMinutes     = 15
	maxScanMinutes     = 7 * 24 * 60
)

// LibraryOptions are a library's scan, metadata and artwork settings, stored as
// libraries.options jsonb. Missing keys take the defaults, so rows written
// before an option existed read back with its default.
type LibraryOptions struct {
	PreferLocalArt  bool           `json:"prefer_local_art"`
	FetchMissingArt bool           `json:"fetch_missing_art"`
	ImageStore      ImageStore     `json:"image_store"`
	Providers       []ImageSource  `json:"providers"`
	Language        string         `json:"language"`
	ReadNFO         bool           `json:"read_nfo"`
	MetadataSource  MetadataSource `json:"metadata_source"`
	// ScanIntervalMinutes is the time between timed scans; 0 turns them off.
	ScanIntervalMinutes int `json:"scan_interval_minutes"`
	// HomeRow gives a videos library its own Recently added row on Home.
	HomeRow bool `json:"home_row"`
	// Trickplay cuts scrub preview sheets for the library's movies and episodes.
	Trickplay bool `json:"trickplay"`
	// Markers finds intros and credits in the library's movies and episodes.
	Markers bool `json:"markers"`
}

// ResolveMetadata picks what to show from an item's .nfo and fetched layers.
// With read_nfo off the .nfo layer is ignored, even if it was stored earlier.
func (o LibraryOptions) ResolveMetadata(nfo, fetched Metadata) Metadata {
	if !o.ReadNFO {
		nfo = Metadata{}
	}
	return o.MetadataSource.Resolve(nfo, fetched)
}

// DefaultLibraryOptions are the settings of a new library.
func DefaultLibraryOptions() LibraryOptions {
	return LibraryOptions{
		PreferLocalArt: true, FetchMissingArt: true, ImageStore: StoreCentral,
		Providers: []ImageSource{SourceTMDB, SourceFanart}, Language: "en", ReadNFO: true,
		MetadataSource: MetaNFOFirst, ScanIntervalMinutes: DefaultScanMinutes, Trickplay: true,
		Markers: true,
	}
}

// UnmarshalJSON fills defaults first, then applies the stored keys.
func (o *LibraryOptions) UnmarshalJSON(b []byte) error {
	type plain LibraryOptions
	p := plain(DefaultLibraryOptions())
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*o = LibraryOptions(p)
	return nil
}

// ErrBadOptions marks options a caller must fix.
var ErrBadOptions = errors.New("invalid library options")

// Validate checks every field.
func (o LibraryOptions) Validate() error {
	if o.ImageStore != StoreCentral && o.ImageStore != StoreMedia {
		return fmt.Errorf("%w: image_store must be central or media", ErrBadOptions)
	}
	for i, p := range o.Providers {
		if p != SourceTMDB && p != SourceFanart {
			return fmt.Errorf("%w: unknown provider %q (want tmdb, fanarttv)", ErrBadOptions, p)
		}
		if slices.Contains(o.Providers[:i], p) {
			return fmt.Errorf("%w: provider %q listed twice", ErrBadOptions, p)
		}
	}
	if !o.MetadataSource.Valid() {
		return fmt.Errorf("%w: metadata_source must be nfo_first, fetch_first, nfo_only or fetch_only", ErrBadOptions)
	}
	if n := o.ScanIntervalMinutes; n != 0 && (n < minScanMinutes || n > maxScanMinutes) {
		return fmt.Errorf("%w: set the timed scan to 0 (off), or %d to %d minutes", ErrBadOptions, minScanMinutes, maxScanMinutes)
	}
	if n := len(o.Language); n != 2 && n != 5 {
		return fmt.Errorf("%w: language must be an ISO 639-1 code like en or en-US", ErrBadOptions)
	}
	return nil
}

// OptionsPatch changes some options; nil fields are left alone.
type OptionsPatch struct {
	PreferLocalArt      *bool           `json:"preferLocalArt"`
	FetchMissingArt     *bool           `json:"fetchMissingArt"`
	ImageStore          *ImageStore     `json:"imageStore"`
	Providers           *[]ImageSource  `json:"providers"`
	Language            *string         `json:"language"`
	ReadNFO             *bool           `json:"readNfo"`
	MetadataSource      *MetadataSource `json:"metadataSource"`
	ScanIntervalMinutes *int            `json:"scanIntervalMinutes"`
	HomeRow             *bool           `json:"homeRow"`
	Trickplay           *bool           `json:"trickplay"`
	Markers             *bool           `json:"markers"`
}

// DecodeOptionsPatch parses a patch body, rejecting unknown keys.
func DecodeOptionsPatch(body []byte) (OptionsPatch, error) {
	var p OptionsPatch
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return p, fmt.Errorf("%w: %v", ErrBadOptions, err)
	}
	return p, nil
}

// Apply returns o with the patch's non-nil fields applied.
func (p OptionsPatch) Apply(o LibraryOptions) LibraryOptions {
	set(&o.PreferLocalArt, p.PreferLocalArt)
	set(&o.FetchMissingArt, p.FetchMissingArt)
	set(&o.ImageStore, p.ImageStore)
	set(&o.Language, p.Language)
	set(&o.ReadNFO, p.ReadNFO)
	set(&o.MetadataSource, p.MetadataSource)
	set(&o.ScanIntervalMinutes, p.ScanIntervalMinutes)
	set(&o.HomeRow, p.HomeRow)
	set(&o.Trickplay, p.Trickplay)
	set(&o.Markers, p.Markers)
	if p.Providers != nil {
		o.Providers = slices.Clone(*p.Providers)
	}
	return o
}

func set[T any](dst *T, v *T) {
	if v != nil {
		*dst = *v
	}
}
