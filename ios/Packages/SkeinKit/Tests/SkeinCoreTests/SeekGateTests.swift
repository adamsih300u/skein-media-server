import XCTest
@testable import SkeinCore

final class SeekGateTests: XCTestCase {
    private let start = Date(timeIntervalSince1970: 1_000)

    func testOnlyTheNewestSeekOpensTheGate() {
        var gate = SeekGate()
        let first = gate.begin(at: start)
        let second = gate.begin(at: start)
        gate.finish(first)
        XCTAssertTrue(gate.isSeeking(at: start))
        gate.finish(second)
        XCTAssertFalse(gate.isSeeking(at: start))
    }

    func testResetForgetsAPendingSeek() {
        var gate = SeekGate()
        let old = gate.begin(at: start)
        gate.reset()
        XCTAssertFalse(gate.isSeeking(at: start))
        _ = gate.begin(at: start)
        gate.finish(old)
        XCTAssertTrue(gate.isSeeking(at: start))
    }

    func testASeekThatNeverLandsTimesOut() {
        var gate = SeekGate()
        _ = gate.begin(at: start)
        XCTAssertTrue(gate.isSeeking(at: start.addingTimeInterval(SeekGate.timeout - 1)))
        XCTAssertFalse(gate.isSeeking(at: start.addingTimeInterval(SeekGate.timeout + 1)))
    }
}
