import SkeinAPI

public typealias PartyInfo = Components.Schemas.PartyInfo
public typealias PartyState = Components.Schemas.PartyState
public typealias PartyAction = Components.Schemas.PartyCommand.actionPayload
public typealias Recipient = Components.Schemas.Recipient
public typealias Recommendation = Components.Schemas.Recommendation
public typealias RecommendTargets = Components.Schemas.RecommendTargets

/// What asking a room for its state can return.
public enum PartyPoll: Sendable {
    case state(PartyState)
    /// The room no longer exists.
    case closed
    /// The room has no seat left.
    case full
}

/// Watch together rooms and the invites that open them (ADR 0011, ADR 0065).
extension SkeinService {
    /// Opens a room for a movie or an episode.
    public func openParty(itemID: String) async throws -> PartyInfo {
        try await call {
            switch try await client.createParty(body: .json(.init(itemId: itemID))) {
            case .created(let created): return try created.body.json
            default: throw SkeinError.server("The server could not open a room. Choose Watch together again.")
            }
        }
    }

    /// Joins the room and reads where it is. Call it every 3 seconds; each call keeps you in for 30.
    public func pollParty(id: String) async throws -> PartyPoll {
        try await call {
            switch try await client.pollParty(path: .init(id: id)) {
            case .ok(let ok): return .state(try ok.body.json)
            case .notFound: return .closed
            case .conflict: return .full
            default: throw SkeinError.server("The room did not answer.")
            }
        }
    }

    /// Plays, pauses or seeks for everyone in the room.
    public func sendPartyCommand(id: String, action: PartyAction, positionMs: Int64) async throws {
        try await call {
            let command = Components.Schemas.PartyCommand(action: action, positionMs: max(positionMs, 0))
            _ = try await client.sendPartyCommand(path: .init(id: id), body: .json(command))
        }
    }

    public func leaveParty(id: String) async throws {
        try await call { _ = try await client.leaveParty(path: .init(id: id)) }
    }

    /// Puts the room on another user's Home row.
    public func inviteToParty(id: String, userID: String) async throws {
        try await call {
            switch try await client.inviteToParty(path: .init(id: id), body: .json(.init(toUser: userID))) {
            case .noContent: return
            default: throw SkeinError.server("The invite did not go out. Choose Invite again.")
            }
        }
    }

    /// The users who can see the title and may be invited to watch it.
    public func recommendTargets(itemID: String) async throws -> RecommendTargets {
        try await call {
            switch try await client.getRecommendTargets(path: .init(id: itemID)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The server could not list who you can invite.")
            }
        }
    }

    /// Titles and rooms others sent you, newest first.
    public func recommendations(limit: Int = 20) async throws -> [Tile] {
        try await call {
            switch try await client.listRecommendations(query: .init(limit: limit)) {
            case .ok(let ok): return try ok.body.json.items.map(Tile.init(recommendation:))
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }
}
