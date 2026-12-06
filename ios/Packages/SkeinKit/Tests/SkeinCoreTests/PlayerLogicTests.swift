import XCTest
@testable import SkeinCore

final class SubtitleTests: XCTestCase {
    private let vtt = """
    WEBVTT

    1
    00:00:01.000 --> 00:00:03.500 align:start
    Hello <i>there</i> &amp; welcome

    00:00:05.000 --> 00:00:07.000
    Second line
    continues

    NOTE ignored
    """

    func testParsesCuesAndStripsMarkup() {
        let cues = WebVTT.parse(vtt)
        XCTAssertEqual(cues.count, 2)
        XCTAssertEqual(cues[0].start, 1.0, accuracy: 0.001)
        XCTAssertEqual(cues[0].end, 3.5, accuracy: 0.001)
        XCTAssertEqual(cues[0].text, "Hello there & welcome")
        XCTAssertEqual(cues[1].text, "Second line\ncontinues")
    }

    func testShortAndLongTimestamps() {
        XCTAssertEqual(WebVTT.timestamp("01:02.500"), 62.5)
        XCTAssertEqual(WebVTT.timestamp("01:00:02,500"), 3602.5)
        XCTAssertNil(WebVTT.timestamp("nonsense"))
    }

    func testTimelineFindsTextAndNextEdge() {
        let timeline = CueTimeline(cues: WebVTT.parse(vtt))
        XCTAssertNil(timeline.text(at: 0.5))
        XCTAssertEqual(timeline.nextEdge(after: 0.5), 1.0)
        XCTAssertEqual(timeline.text(at: 2), "Hello there & welcome")
        XCTAssertEqual(timeline.nextEdge(after: 2), 3.5)
        XCTAssertNil(timeline.text(at: 4))
        XCTAssertEqual(timeline.nextEdge(after: 4), 5.0)
        XCTAssertNil(timeline.nextEdge(after: 8))
    }

    func testOverlappingCuesShowTogether() {
        let timeline = CueTimeline(cues: [
            SubtitleCue(start: 1, end: 10, text: "long"),
            SubtitleCue(start: 2, end: 3, text: "short"),
        ])
        XCTAssertEqual(timeline.text(at: 2.5), "long\nshort")
        XCTAssertEqual(timeline.nextEdge(after: 2.5), 3)
        XCTAssertEqual(timeline.text(at: 5), "long")
    }
}

final class PowerPolicyTests: XCTestCase {
    func testNormalConditionsAddNoLimits() {
        let tuning = PowerPolicy.tuning(for: PowerConditions(), screenShortSide: 1170, audioOnly: false)
        XCTAssertEqual(tuning.peakBitRate, 0)
        XCTAssertNil(tuning.maxVideoHeight)
        XCTAssertEqual(tuning.forwardBufferSeconds, 0)
        XCTAssertTrue(tuning.prefetchNext)
    }

    func testLowPowerModeTrimsWork() {
        let tuning = PowerPolicy.tuning(for: PowerConditions(lowPowerMode: true), screenShortSide: 2160, audioOnly: false)
        XCTAssertEqual(tuning.maxVideoHeight, 1080)
        XCTAssertEqual(tuning.peakBitRate, 8_000_000)
        XCTAssertEqual(tuning.progressInterval, 30)
        XCTAssertFalse(tuning.prefetchNext)
    }

    func testStrictestCapWins() {
        let now = PowerConditions(lowPowerMode: true, thermal: .serious, expensiveNetwork: true, constrainedNetwork: true)
        let tuning = PowerPolicy.tuning(for: now, screenShortSide: 1170, audioOnly: false)
        XCTAssertEqual(tuning.peakBitRate, 2_500_000)
        XCTAssertEqual(tuning.maxVideoHeight, 720)
        XCTAssertEqual(tuning.forwardBufferSeconds, 10)
    }

    func testAudioIgnoresVideoCaps() {
        let now = PowerConditions(lowPowerMode: true, constrainedNetwork: true)
        let tuning = PowerPolicy.tuning(for: now, screenShortSide: 1170, audioOnly: true)
        XCTAssertEqual(tuning.peakBitRate, 0)
        XCTAssertNil(tuning.maxVideoHeight)
        XCTAssertEqual(tuning.progressInterval, 30)
    }
}

final class ProgressReporterTests: XCTestCase {
    func testSpacesReportsAndSkipsRepeats() {
        var reporter = ProgressReporter(interval: 15)
        XCTAssertFalse(reporter.shouldReport(positionMs: 0, now: 0))
        XCTAssertTrue(reporter.shouldReport(positionMs: 1_000, now: 0))
        XCTAssertFalse(reporter.shouldReport(positionMs: 5_000, now: 5))
        XCTAssertTrue(reporter.shouldReport(positionMs: 16_000, now: 16))
        XCTAssertFalse(reporter.shouldReport(positionMs: 16_000, now: 40, force: true))
    }

    func testForceSkipsTheSpacing() {
        var reporter = ProgressReporter(interval: 15)
        XCTAssertTrue(reporter.shouldReport(positionMs: 1_000, now: 0))
        XCTAssertTrue(reporter.shouldReport(positionMs: 2_000, now: 1, force: true))
    }
}
