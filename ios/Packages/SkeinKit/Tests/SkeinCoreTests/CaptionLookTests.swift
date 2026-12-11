import XCTest
import SkeinAPI
@testable import SkeinCore

final class CaptionLookTests: XCTestCase {
    func testMapsTheServersValues() {
        let style = CaptionStyle(position: 20, size: .xlarge, background: .box, color: .yellow)
        let look = CaptionLook(style)
        XCTAssertEqual(look.scale, 1.7)
        XCTAssertEqual(look.bottomShare, 0.2, accuracy: 0.0001)
        XCTAssertEqual(look.backing, .box)
        XCTAssertTrue(look.isYellow)
    }

    func testDefaultsMatchTheWebApp() {
        let style = CaptionStyle(position: 14, size: .medium, background: .shadow, color: .white)
        XCTAssertEqual(CaptionLook(style), CaptionLook.standard)
    }

    func testKeepsThePositionInRange() {
        let style = CaptionStyle(position: 90, size: .small, background: .none, color: .white)
        XCTAssertEqual(CaptionLook(style).bottomShare, 0.4, accuracy: 0.0001)
    }
}
