import Foundation
import SkeinAPI
import XCTest
@testable import SkeinCore

final class TitlePageTests: XCTestCase {
    private func decode<T: Decodable>(_ type: T.Type, _ json: String) throws -> T {
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        return try decoder.decode(type, from: Data(json.utf8))
    }

    func testFactsAndResume() throws {
        let detail = try decode(ItemDetail.self, """
        {"id":"a","libraryId":"b","kind":"movie","name":"Film","year":1999,
         "durationMs":6720000,"dateAdded":"2026-01-01T00:00:00Z","streams":[],
         "userData":{"played":false,"playCount":0,"isFavorite":false,"positionMs":90000},
         "metadata":{"genres":[],"cast":[],"contentRating":"PG","rating":7.25}}
        """)
        let page = TitlePage(detail: detail)
        XCTAssertEqual(page.facts, ["1999", "1h 52m", "PG", "★ 7.3"])
        XCTAssertEqual(page.resumeSeconds, 90)
        XCTAssertEqual(page.secondsLeft, 6630)
        XCTAssertTrue(page.isPlayable)
        XCTAssertTrue(page.tile.opensPage)
    }

    func testFilesListEveryVersionLeadFirst() throws {
        let detail = try decode(ItemDetail.self, """
        {"id":"a","libraryId":"b","kind":"episode","name":"Ep","dateAdded":"2026-01-01T00:00:00Z","streams":[],
         "versions":[
          {"id":"11111111-1111-1111-1111-111111111111","name":"1080p h264","container":"mkv","sizeBytes":5368709120,"lead":true,"path":"/tv/a.mkv","streams":[]},
          {"id":"22222222-2222-2222-2222-222222222222","name":"1080p hevc","container":"mkv","sizeBytes":1395864371,"lead":false,"streams":[]}]}
        """)
        let files = TitlePage(detail: detail).files
        XCTAssertEqual(files.map(\.name), ["1080p h264", "1080p hevc"])
        XCTAssertEqual(files[0].facts, "MKV · 5.0 GB · main file")
        XCTAssertEqual(files[1].facts, "MKV · 1.3 GB")
        XCTAssertEqual(files[0].path, "/tv/a.mkv")
        XCTAssertNil(files[1].path)
    }

    func testSingleFileHasNoFilesList() throws {
        let detail = try decode(ItemDetail.self, """
        {"id":"a","libraryId":"b","kind":"movie","name":"Film","dateAdded":"2026-01-01T00:00:00Z","streams":[]}
        """)
        XCTAssertTrue(TitlePage(detail: detail).files.isEmpty)
    }

    func testExtrasKeepServerOrderAndStartFromTheBeginning() throws {
        let extras = try decode([Extra].self, """
        [{"id":"1","parentId":"p","kind":"trailer","heading":"Trailers","name":"One"},
         {"id":"2","parentId":"p","kind":"short","heading":"Shorts","name":"Two"},
         {"id":"3","parentId":"p","kind":"trailer","heading":"Trailers","name":"Three"}]
        """)
        let groups = ExtraGroup.group(extras)
        XCTAssertEqual(groups.map(\.heading), ["Trailers", "Shorts"])
        XCTAssertEqual(groups[0].tiles.map(\.title), ["One", "Three"])
        XCTAssertTrue(groups[0].tiles.allSatisfy { $0.fromStart && !$0.opensPage })
    }
}
