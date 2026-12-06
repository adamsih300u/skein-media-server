import AVFoundation
import SwiftUI

/// The picture, drawn by AVPlayerLayer so frames go from the hardware decoder
/// to the display without passing through SwiftUI. When the app is in the
/// background the layer lets go of the player, so no frames are rendered
/// for a screen nobody can see; audio carries on.
struct VideoSurface: UIViewRepresentable {
    let player: AVPlayer
    let active: Bool

    func makeUIView(context: Context) -> PlayerLayerView {
        let view = PlayerLayerView()
        view.playerLayer.videoGravity = .resizeAspect
        view.backgroundColor = .black
        return view
    }

    func updateUIView(_ view: PlayerLayerView, context: Context) {
        view.playerLayer.player = active ? player : nil
    }
}

final class PlayerLayerView: UIView {
    override class var layerClass: AnyClass { AVPlayerLayer.self }
    var playerLayer: AVPlayerLayer { layer as! AVPlayerLayer }
}
