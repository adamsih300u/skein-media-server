package media

// ExtraKind is the type of bonus content attached to a movie. The names are
// Jellyfin's ExtraType values, lowercased, so every layer spells them alike.
// Values match the extras.kind column.
type ExtraKind string

const (
	ExtraTrailer         ExtraKind = "trailer"
	ExtraBehindTheScenes ExtraKind = "behindthescenes"
	ExtraDeletedScene    ExtraKind = "deletedscene"
	ExtraFeaturette      ExtraKind = "featurette"
	ExtraInterview       ExtraKind = "interview"
	ExtraScene           ExtraKind = "scene"
	ExtraShort           ExtraKind = "short"
	ExtraClip            ExtraKind = "clip"
	ExtraOther           ExtraKind = "other" // bloopers, outtakes, gag reels, anything else
)

// ExtraKinds lists every kind in display order.
var ExtraKinds = []ExtraKind{
	ExtraTrailer, ExtraBehindTheScenes, ExtraDeletedScene, ExtraFeaturette,
	ExtraInterview, ExtraScene, ExtraShort, ExtraClip, ExtraOther,
}

// Valid reports whether k is a known extra kind.
func (k ExtraKind) Valid() bool {
	for _, v := range ExtraKinds {
		if k == v {
			return true
		}
	}
	return false
}

// Rank is the kind's place in display order; unknown kinds sort last.
func (k ExtraKind) Rank() int {
	for i, v := range ExtraKinds {
		if k == v {
			return i
		}
	}
	return len(ExtraKinds)
}

// Heading titles a section holding the extras of this kind. The server sends
// it, so every client words the sections the same way.
func (k ExtraKind) Heading() string {
	switch k {
	case ExtraBehindTheScenes:
		return k.Label()
	case ExtraOther:
		return "Other extras"
	}
	return k.Label() + "s"
}

// Label is the name clients show for the kind.
func (k ExtraKind) Label() string {
	switch k {
	case ExtraTrailer:
		return "Trailer"
	case ExtraBehindTheScenes:
		return "Behind the scenes"
	case ExtraDeletedScene:
		return "Deleted scene"
	case ExtraFeaturette:
		return "Featurette"
	case ExtraInterview:
		return "Interview"
	case ExtraScene:
		return "Scene"
	case ExtraShort:
		return "Short"
	case ExtraClip:
		return "Clip"
	}
	return "Extra"
}
