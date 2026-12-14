import SkeinCore
import SwiftUI

/// Every file of a title that keeps more than one, such as a converted copy
/// beside the original. Admins also see the path.
struct FilesSection: View {
    let files: [FileRow]
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        if !files.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                Text("Files").font(.title3.bold())
                ForEach(files) { file in
                    VStack(alignment: .leading, spacing: 2) {
                        HStack(spacing: 10) {
                            Text(file.name).font(.subheadline.weight(.semibold))
                            Text(file.facts).font(.caption).foregroundStyle(theme.colors.muted)
                        }
                        if let path = file.path {
                            Text(path).font(.caption2.monospaced())
                                .foregroundStyle(theme.colors.muted)
                                .textSelection(.enabled)
                        }
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal)
        }
    }
}
