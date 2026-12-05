package playback

import "strings"

// Family maps a file extension to its container family, so ".m4v" and ".mov"
// count as MP4 and ".mkv" as Matroska.
func Family(ext string) string {
	switch e := strings.TrimPrefix(strings.ToLower(ext), "."); e {
	case "mp4", "m4v", "mov":
		return "mp4"
	case "m4a", "m4b":
		return "m4a"
	case "mkv", "mka":
		return "matroska"
	case "ts", "m2ts", "mts":
		return "mpegts"
	default:
		return e
	}
}

// MIME is the Content-Type for a container family.
func MIME(family string) string {
	switch family {
	case "mp4":
		return "video/mp4"
	case "webm":
		return "video/webm"
	case "matroska":
		return "video/x-matroska"
	case "mpegts":
		return "video/mp2t"
	case "m4a":
		return "audio/mp4"
	case "flac":
		return "audio/flac"
	case "mp3":
		return "audio/mpeg"
	case "ogg", "oga", "opus":
		return "audio/ogg"
	case "wav":
		return "audio/wav"
	case "aac":
		return "audio/aac"
	case "avi":
		return "video/x-msvideo"
	default:
		return "application/octet-stream"
	}
}
