import SkeinAPI
import XCTest
@testable import SkeinCore

final class PlaybackStatsTests: XCTestCase {
    func testRowsUseTheServersWordsAndSkipUnknowns() {
        let plan = PlaybackPlan(
            mode: .transcode,
            summary: "transcode over HLS: video copied, audio converted",
            container: "matroska",
            audioIndex: 1,
            videoStream: .init(index: 0, _type: .video, codec: "hevc", width: 1920, height: 800, bitDepth: 10),
            audioTracks: [.init(index: 1, _type: .audio, codec: "dts", language: "eng", channels: 6)],
            reasons: [.init(part: .audio, value: "dts", text: "this device can't play dts audio")]
        )
        var live = LivePlayback()
        live.position = 12
        live.duration = 100

        let rows = PlaybackStats.rows(plan: plan, live: live)

        XCTAssertEqual(rows.map(\.label), ["Delivery", "Container", "Source video", "Source audio", "Because", "Buffer", "Position"])
        XCTAssertEqual(rows[0].value, plan.summary)
        XCTAssertEqual(rows[2].value, "hevc 1920x800, 10-bit")
        XCTAssertEqual(rows[3].value, "dts 6ch, eng")
        XCTAssertEqual(rows[4].value, "this device can't play dts audio")
        XCTAssertEqual(rows[6].value, "12.0 s of 100.0 s")
    }
}
