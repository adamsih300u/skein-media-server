import XCTest
@testable import SkeinCore

final class ScrubFrameTests: XCTestCase {
    private let layout = Trickplay(
        intervalMs: 10_000, width: 320, height: 180, columns: 10, rows: 10, frames: 151, sheets: 2)

    func testFindsTheFrameInTheFirstSheet() {
        XCTAssertEqual(ScrubFrame.place(layout: layout, seconds: 0),
                       FramePlace(sheet: 0, x: 0, y: 0, width: 320, height: 180))
        XCTAssertEqual(ScrubFrame.place(layout: layout, seconds: 125),
                       FramePlace(sheet: 0, x: 2 * 320, y: 180, width: 320, height: 180))
    }

    func testFindsTheFrameInALaterSheet() {
        XCTAssertEqual(ScrubFrame.place(layout: layout, seconds: 1_000),
                       FramePlace(sheet: 1, x: 0, y: 0, width: 320, height: 180))
    }

    func testStaysOnTheLastFrame() {
        XCTAssertEqual(ScrubFrame.place(layout: layout, seconds: 99_999)?.sheet, 1)
        XCTAssertEqual(ScrubFrame.place(layout: layout, seconds: -5)?.x, 0)
    }

    func testShowsNothingWhenTheSheetsFallShort() {
        let short = Trickplay(intervalMs: 10_000, width: 320, height: 180, columns: 10, rows: 10, frames: 151, sheets: 1)
        XCTAssertNil(ScrubFrame.place(layout: short, seconds: 1_000))
    }
}
