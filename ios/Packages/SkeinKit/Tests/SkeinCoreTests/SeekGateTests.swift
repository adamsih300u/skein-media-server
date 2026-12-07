import XCTest
@testable import SkeinCore

final class SeekGateTests: XCTestCase {
    func testOnlyTheNewestSeekOpensTheGate() {
        var gate = SeekGate()
        let first = gate.begin()
        let second = gate.begin()
        gate.finish(first)
        XCTAssertTrue(gate.isSeeking)
        gate.finish(second)
        XCTAssertFalse(gate.isSeeking)
    }

    func testResetForgetsAPendingSeek() {
        var gate = SeekGate()
        let old = gate.begin()
        gate.reset()
        XCTAssertFalse(gate.isSeeking)
        _ = gate.begin()
        gate.finish(old)
        XCTAssertTrue(gate.isSeeking)
    }
}
