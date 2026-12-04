package media

// ImageKind is the role an image plays. Values match item_images.kind and
// map one-to-one onto Jellyfin's ImageType (see compat/jellyfin).
type ImageKind string

const (
	ImagePrimary  ImageKind = "primary"  // poster, season poster, episode still
	ImageBackdrop ImageKind = "backdrop" // fanart
	ImageLogo     ImageKind = "logo"     // clear logo
	ImageThumb    ImageKind = "thumb"    // landscape
	ImageBanner   ImageKind = "banner"
	ImageArt      ImageKind = "art"  // clear art
	ImageDisc     ImageKind = "disc" // disc art
)

// ImageKinds lists every kind in display priority order.
var ImageKinds = []ImageKind{ImagePrimary, ImageBackdrop, ImageLogo, ImageThumb, ImageBanner, ImageArt, ImageDisc}

// Valid reports whether k is a known kind.
func (k ImageKind) Valid() bool {
	for _, v := range ImageKinds {
		if v == k {
			return true
		}
	}
	return false
}

// Transparent reports whether images of this kind usually carry alpha and
// must stay PNG when resized.
func (k ImageKind) Transparent() bool { return k == ImageLogo || k == ImageArt || k == ImageDisc }

// ImageSource is where an image came from. Values match item_images.source
// and the provider names used in library options.
type ImageSource string

const (
	SourceLocal  ImageSource = "local"
	SourceTMDB   ImageSource = "tmdb"
	SourceFanart ImageSource = "fanarttv"
)

// Valid reports whether s is a known source.
func (s ImageSource) Valid() bool { return s == SourceLocal || s == SourceTMDB || s == SourceFanart }

// ImageLocation says where an image file lives. Values match item_images.location.
type ImageLocation string

const (
	LocationLocal   ImageLocation = "local"   // sidecar found next to the media; never written by Skein
	LocationCentral ImageLocation = "central" // under /config/metadata
	LocationMedia   ImageLocation = "media"   // written by Skein next to the media
)

// WantedImages lists the kinds Skein tries to fill for each item kind.
var WantedImages = map[ItemKind][]ImageKind{
	Movie:   {ImagePrimary, ImageBackdrop, ImageLogo, ImageThumb, ImageBanner, ImageArt, ImageDisc},
	Series:  {ImagePrimary, ImageBackdrop, ImageLogo, ImageThumb, ImageBanner, ImageArt},
	Season:  {ImagePrimary},
	Episode: {ImagePrimary},
}
