import Foundation
import SkeinAPI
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

    private func item(favorite: Bool = false) throws -> Item {
        let json = """
        {"id":"a","libraryId":"b","kind":"episode","name":"Pilot","seriesName":"Show",
         "indexNumber":4,"parentIndexNumber":2,"dateAdded":"2026-01-01T00:00:00Z",
         "userData":{"played":false,"playCount":0,"isFavorite":\(favorite),"positionMs":0}}
        """
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        return try decoder.decode(Item.self, from: Data(json.utf8))
    }

    func testServerCaptionReplacesTheBuiltOne() throws {
        XCTAssertEqual(Tile(item: try item()).subtitle, "Show S2E4")
        XCTAssertEqual(Tile(item: try item(), caption: "Next: S2E4").subtitle, "Next: S2E4")
        XCTAssertEqual(Tile(item: try item(), caption: nil).subtitle, "Show S2E4")
        XCTAssertEqual(Tile(item: try item(), caption: "").subtitle, "Show S2E4")
    }

    func testFavoriteComesFromUserData() throws {
        XCTAssertTrue(Tile(item: try item(favorite: true)).favorite)
        XCTAssertFalse(Tile(item: try item()).favorite)
    }
}
