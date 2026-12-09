package jellyfin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/libtile"
	"github.com/adamsih300u/skein/internal/media"
)

// imageTypes maps Jellyfin's ImageType names onto Skein's kinds.
var imageTypes = map[string]media.ImageKind{
	"primary": media.ImagePrimary, "backdrop": media.ImageBackdrop, "logo": media.ImageLogo,
	"thumb": media.ImageThumb, "banner": media.ImageBanner, "art": media.ImageArt, "disc": media.ImageDisc,
}

// jfNames is the reverse, for ImageTags keys.
var jfNames = map[media.ImageKind]string{
	media.ImagePrimary: "Primary", media.ImageLogo: "Logo", media.ImageThumb: "Thumb",
	media.ImageBanner: "Banner", media.ImageArt: "Art", media.ImageDisc: "Disc",
}

// image is GET/HEAD /Items/{id}/Images/{type}[/{index}]. Like Jellyfin it
// needs no token. Sizing comes from maxWidth/maxHeight, or width/height and
// fillWidth/fillHeight treated as bounds.
func (a *api) image(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("itemId"))
	kind, ok := imageTypes[strings.ToLower(r.PathValue("imageType"))]
	if err != nil || !ok || a.Art == nil {
		http.NotFound(w, r)
		return
	}
	idx, _ := strconv.Atoi(r.PathValue("imageIndex"))
	ps := readParams(r)
	if tag := ps.str("Tag"); kind == media.ImagePrimary && tag != "" {
		// A library's Primary image is the shared tile picture, named by its tag.
		if a.Art.WriteTile(w, r, tag, first(ps.int("MaxWidth", 0), ps.int("Width", 0), ps.int("FillWidth", 0))) {
			return
		}
	}
	a.Art.Write(w, r, artwork.Request{
		ItemID: id, Kind: kind, Index: idx,
		MaxWidth:  first(ps.int("MaxWidth", 0), ps.int("Width", 0), ps.int("FillWidth", 0)),
		MaxHeight: first(ps.int("MaxHeight", 0), ps.int("Height", 0), ps.int("FillHeight", 0)),
		Quality:   ps.int("Quality", 0), Tagged: ps.str("Tag") != "",
	})
}

// tiles makes library tile tags, the same ones the native API hands out.
func (a *api) tiles() libtile.Maker { return libtile.Maker{Art: a.Art, Appearance: a.Appearance} }

func first(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

// applyTags fills a DTO's ImageTags and BackdropImageTags.
func applyTags(d *BaseItemDto, tags map[media.ImageKind]string) {
	for k, t := range tags {
		if k == media.ImageBackdrop {
			d.BackdropImageTags = []string{t}
			continue
		}
		if name, ok := jfNames[k]; ok {
			d.ImageTags[name] = t
		}
	}
}
