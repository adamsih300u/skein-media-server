import SkeinCore
import SwiftUI

/// Watch together: start a room, or invite someone to it (ADR 0065). The room
/// opens on first use and stays while this page is open.
struct PartyMenu: View {
    let tile: Tile
    @Binding var notice: String?
    @Environment(SessionManager.self) private var session
    @Environment(\.playAction) private var play
    @State private var room: String?
    @State private var people: [Recipient] = []

    var body: some View {
        Menu {
            Button("Start watching") { Task { await start() } }
            ForEach(people, id: \.id) { person in
                Button("Invite \(person.name)") { Task { await invite(person) } }
            }
        } label: {
            Label("Watch together", systemImage: "person.2.fill")
        }
        .buttonStyle(.bordered)
        .task(id: tile.id) { await loadPeople() }
    }

    private func loadPeople() async {
        guard let service = session.service else { return }
        people = (try? await service.recommendTargets(itemID: tile.id).candidates) ?? []
    }

    private func start() async {
        guard let id = await openRoom() else { return }
        var host = tile
        host.fromStart = true
        host.partyID = id
        host.isHost = true
        play(host)
    }

    private func invite(_ person: Recipient) async {
        guard let id = await openRoom(), let service = session.service else { return }
        do {
            try await service.inviteToParty(id: id, userID: person.id)
            notice = "Invited \(person.name). Choose Start watching when you are ready."
        } catch {
            notice = Self.message(error)
        }
    }

    private func openRoom() async -> String? {
        if let room { return room }
        guard let service = session.service else { return nil }
        do {
            let info = try await service.openParty(itemID: tile.id)
            room = info.id
            return info.id
        } catch {
            notice = Self.message(error)
            return nil
        }
    }

    private static func message(_ error: Error) -> String {
        (error as? SkeinError)?.message ?? error.localizedDescription
    }
}
