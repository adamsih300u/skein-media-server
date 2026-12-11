import SkeinCore
import SwiftUI
import UIKit

/// The preview frames of one title. A sheet loads when a drag first needs it.
/// The layout rule is `ScrubFrame`; this class only fetches and crops.
@MainActor
final class ScrubFrames {
    private let id: String
    private let layout: Trickplay
    private let service: SkeinService
    private var sheets: [Int: CGImage] = [:]
    private var loading: Set<Int> = []

    /// Returns the frames for a title, or nil when it has none yet.
    static func open(id: String, service: SkeinService) async -> ScrubFrames? {
        guard let layout = try? await service.trickplay(id: id) else { return nil }
        return ScrubFrames(id: id, layout: layout, service: service)
    }

    private init(id: String, layout: Trickplay, service: SkeinService) {
        self.id = id
        self.layout = layout
        self.service = service
    }

    /// The frame at `seconds`, or nil while its sheet loads. Call again later.
    func frame(at seconds: Double, onLoad: @escaping () -> Void) -> UIImage? {
        guard let place = ScrubFrame.place(layout: layout, seconds: seconds) else { return nil }
        guard let sheet = sheets[place.sheet] else {
            fetch(place.sheet, onLoad: onLoad)
            return nil
        }
        let rect = CGRect(x: place.x, y: place.y, width: place.width, height: place.height)
        return sheet.cropping(to: rect).map(UIImage.init(cgImage:))
    }

    private func fetch(_ n: Int, onLoad: @escaping () -> Void) {
        guard loading.insert(n).inserted else { return }
        Task {
            defer { loading.remove(n) }
            guard let data = try? await service.trickplaySheet(id: id, sheet: n),
                  let image = UIImage(data: data)?.cgImage else { return }
            sheets[n] = image
            onLoad()
        }
    }
}
