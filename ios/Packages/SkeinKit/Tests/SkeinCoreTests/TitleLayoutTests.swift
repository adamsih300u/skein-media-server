import XCTest
@testable import SkeinCore

final class TitleLayoutTests: XCTestCase {
    func testPhonesAreWideOnlyWhenTurned() {
        XCTAssertFalse(TitleLayout(width: 393, height: 750).isWide)
        XCTAssertTrue(TitleLayout(width: 734, height: 330).isWide)
        XCTAssertTrue(TitleLayout(width: 667, height: 320).isWide)
    }

    func testPadFollowsItsOrientation() {
        XCTAssertFalse(TitleLayout(width: 820, height: 1100).isWide)
        XCTAssertTrue(TitleLayout(width: 1180, height: 740).isWide)
    }

    func testPosterSizeFollowsTheArtworkShape() {
        let tall = TitleLayout(width: 393, height: 750)
        XCTAssertEqual(tall.posterWidth(aspect: 2.0 / 3.0), 110)
        XCTAssertEqual(tall.posterWidth(aspect: 16.0 / 9.0), 160)
        let wide = TitleLayout(width: 734, height: 330)
        XCTAssertEqual(wide.posterWidth(aspect: 2.0 / 3.0), 150)
        XCTAssertEqual(wide.posterWidth(aspect: 1), 170)
    }
}
