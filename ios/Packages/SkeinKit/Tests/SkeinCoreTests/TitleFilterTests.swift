import SkeinAPI
import XCTest
@testable import SkeinCore

final class TitleFilterTests: XCTestCase {
    func testOneChoiceReachesTheServer() {
        let library = TitleScope.library("lib")
        XCTAssertEqual(TitleFilter.genre("War").genre, "War")
        XCTAssertNil(TitleFilter.genre("War").collectionID(in: library))
        XCTAssertEqual(TitleFilter.collection(id: "c1", name: "Christmas").collectionID(in: library), "c1")
        XCTAssertNil(TitleFilter.all.collectionID(in: library))
        XCTAssertNil(TitleFilter.all.label)
    }

    func testACollectionKeepsItsOwnIdWhenNarrowed() {
        let scope = TitleScope.collection("c1")
        XCTAssertEqual(TitleFilter.genre("Comedy").collectionID(in: scope), "c1")
        XCTAssertNil(scope.libraryID)
    }

    func testEntriesKeepTheServersOrder() {
        let filters = ItemFilters(
            genres: [.init(name: "Comedy", count: 2), .init(name: "War", count: 1)],
            collections: [.init(id: "c1", name: "Christmas", count: 3)])
        XCTAssertEqual(filters.genreEntries.map(\.label), ["Comedy", "War"])
        XCTAssertEqual(filters.collectionEntries.first?.filter, .collection(id: "c1", name: "Christmas"))
        XCTAssertFalse(filters.isEmpty)
        XCTAssertTrue(ItemFilters(genres: [], collections: []).isEmpty)
    }

    func testOnlyMoviesAndShowsHaveThePanel() {
        XCTAssertTrue(TitleFilter.applies(to: .series))
        XCTAssertFalse(TitleFilter.applies(to: .album))
    }
}
