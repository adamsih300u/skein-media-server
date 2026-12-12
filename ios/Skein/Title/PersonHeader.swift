import SkeinAPI
import SkeinCore
import SwiftUI

/// The photo, roles and bio at the top of a person's page. The bio carries its
/// source under it.
struct PersonHeader: View {
    let detail: PersonDetail
    let server: ServerAddress
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        HStack(alignment: .top, spacing: 16) {
            if let tag = detail.imageTag {
                AsyncImage(url: ImageURL.person(server: server, id: detail.id, tag: tag)) { phase in
                    if let image = phase.image {
                        image.resizable().scaledToFill()
                    } else {
                        Rectangle().fill(theme.colors.panel)
                    }
                }
                .frame(width: 100, height: 150)
                .clipShape(RoundedRectangle(cornerRadius: 8))
            }
            VStack(alignment: .leading, spacing: 8) {
                if !facts.isEmpty {
                    Text(facts).font(.caption).foregroundStyle(theme.colors.muted)
                }
                if let bio = detail.bio {
                    Text(bio).font(.subheadline)
                    if let source = detail.bioSource {
                        credit(source)
                    }
                }
            }
            Spacer(minLength: 0)
        }
        .padding([.horizontal, .top])
    }

    private var facts: String {
        var parts = detail.roles
        if let year = detail.birthYear { parts.append("born \(year)") }
        return parts.joined(separator: " · ")
    }

    @ViewBuilder
    private func credit(_ source: PersonBioSource) -> some View {
        let licence = source.licence.map { ", \($0)" } ?? ""
        if let url = URL(string: source.url) {
            Link("Source: \(source.name)\(licence)", destination: url).font(.caption)
        } else {
            Text("Source: \(source.name)\(licence)").font(.caption).foregroundStyle(theme.colors.muted)
        }
    }
}
