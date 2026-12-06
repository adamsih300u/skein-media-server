import XCTest
@testable import SkeinCore

final class TileTests: XCTestCase {
    func testProgressHiddenWhenNearlyFinishedOrUnstarted() {
        XCTAssertNil(Tile.progress(position: 0, duration: 1000))
        XCTAssertNil(Tile.progress(position: nil, duration: 1000))
        XCTAssertNil(Tile.progress(position: 980, duration: 1000))
        XCTAssertEqual(Tile.progress(position: 500, duration: 1000), 0.5)
    }

    func testContainersOpenLists() {
        XCTAssertTrue(Tile.containers.contains(.series))
        XCTAssertTrue(Tile.containers.contains(.book))
        XCTAssertFalse(Tile.containers.contains(.movie))
        XCTAssertFalse(Tile.containers.contains(.episode))
        XCTAssertFalse(Tile.containers.contains(.track))
    }
}
