import XCTest
@testable import SkeinCore

final class PartySyncTests: XCTestCase {
    func testPlayerFollowsARoomThatPlays() {
        let moves = PartySync.moves(positionMs: 10_000, playing: true, age: 2, playerPlaying: false, playerSeconds: 12)
        XCTAssertEqual(moves, [.play])
    }

    func testPlayerPausesWithARoomThatPaused() {
        let moves = PartySync.moves(positionMs: 10_000, playing: false, age: 5, playerPlaying: true, playerSeconds: 10)
        XCTAssertEqual(moves, [.pause])
    }

    func testPausedRoomDoesNotMoveWithTime() {
        let moves = PartySync.moves(positionMs: 10_000, playing: false, age: 30, playerPlaying: false, playerSeconds: 10.5)
        XCTAssertEqual(moves, [])
    }

    func testDriftPastTheLimitSeeksToWhereTheRoomIs() {
        let moves = PartySync.moves(positionMs: 60_000, playing: true, age: 1, playerPlaying: true, playerSeconds: 20)
        XCTAssertEqual(moves, [.seek(61)])
    }

    func testSmallDriftIsLeftAlone() {
        let moves = PartySync.moves(positionMs: 60_000, playing: true, age: 0, playerPlaying: true, playerSeconds: 60.8)
        XCTAssertEqual(moves, [])
    }

    func testAStateOlderThanYourCommandIsIgnoredForSixSeconds() {
        var sync = PartySync()
        XCTAssertTrue(sync.accept(rev: 4, now: 0))
        sync.noteCommand(at: 10)
        XCTAssertFalse(sync.accept(rev: 4, now: 12))
        XCTAssertTrue(sync.accept(rev: 5, now: 13))
    }

    func testTheShieldEndsAfterSixSeconds() {
        var sync = PartySync()
        XCTAssertTrue(sync.accept(rev: 4, now: 0))
        sync.noteCommand(at: 10)
        XCTAssertTrue(sync.accept(rev: 4, now: 16.5))
    }
}
