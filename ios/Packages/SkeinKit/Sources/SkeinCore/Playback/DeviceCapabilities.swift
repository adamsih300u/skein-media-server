import Foundation
import SkeinAPI
#if canImport(VideoToolbox)
import VideoToolbox
#endif

typealias Caps = Components.Schemas.PlaybackCaps
typealias CodecProfile = Components.Schemas.CodecProfile
typealias CodecLimit = Components.Schemas.CodecLimit

/// What this Apple device plays without the server converting anything, in
/// the server's (ffprobe) names. The server compares it with each file's
/// streams and converts only what is not listed, exactly as it does for the
/// web client. Nothing here knows about files.
public struct DeviceCapabilities: Sendable, Equatable {
    public var hevc: Bool
    public var av1: Bool
    /// When set, the server scales anything taller down while converting, so
    /// a phone on battery is not sent more picture than it is worth decoding.
    /// Files that play directly are not affected.
    public var maxHeight: Int?

    public init(hevc: Bool, av1: Bool, maxHeight: Int? = nil) {
        self.hevc = hevc
        self.av1 = av1
        self.maxHeight = maxHeight
    }

    /// The running device's hardware decoders.
    public static var current: DeviceCapabilities {
        #if canImport(VideoToolbox)
        return DeviceCapabilities(
            hevc: VTIsHardwareDecodeSupported(kCMVideoCodecType_HEVC),
            av1: VTIsHardwareDecodeSupported(kCMVideoCodecType_AV1)
        )
        #else
        return DeviceCapabilities(hevc: true, av1: false)
        #endif
    }

    /// AVPlayer opens MP4/MOV and HLS. Matroska and WebM are not listed, so the
    /// server remuxes them into HLS without re-encoding the video.
    func videoCodecs() -> [String] {
        var codecs = ["h264"]
        if hevc { codecs.append("hevc") }
        if av1 { codecs.append("av1") }
        return codecs
    }

    func request() -> Caps {
        let audioInMP4 = ["aac", "mp3", "ac3", "eac3", "alac"]
        var profiles = [CodecProfile(container: "mp4", video: videoCodecs(), audio: audioInMP4)]
        // Music and audiobook files play as they are.
        profiles += [
            CodecProfile(container: "m4a", video: [], audio: ["aac", "alac"]),
            CodecProfile(container: "mp3", video: [], audio: ["mp3"]),
            CodecProfile(container: "flac", video: [], audio: ["flac"]),
            CodecProfile(container: "wav", video: [], audio: ["pcm_s16le", "pcm_s24le"]),
            CodecProfile(container: "aac", video: [], audio: ["aac"]),
        ]
        // Apple decoders take 8-bit H.264 only; 10-bit H.264 gets converted.
        var limits = [CodecLimit(codec: "h264", maxBitDepth: 8, maxHeight: maxHeight)]
        // HEVC and AV1 decode 10-bit in hardware where they decode at all.
        limits.append(CodecLimit(codec: "vp9", maxBitDepth: 8))
        for codec in ["hevc", "av1"] where maxHeight != nil {
            limits.append(CodecLimit(codec: codec, maxHeight: maxHeight))
        }
        return Caps(profiles: profiles, limits: limits)
    }
}
