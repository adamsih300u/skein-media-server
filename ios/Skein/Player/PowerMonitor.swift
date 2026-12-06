import Foundation
import Network
import SkeinCore

/// Watches Low Power Mode, heat and the kind of network, and tells the player
/// when any of them change. Event driven: nothing polls. The rules that turn
/// these into settings live in SkeinCore's `PowerPolicy`.
@MainActor
final class PowerMonitor {
    private(set) var conditions = PowerConditions()
    var onChange: ((PowerConditions) -> Void)?

    private let path = NWPathMonitor()
    private var observers: [NSObjectProtocol] = []
    private var expensive = false
    private var constrained = false

    init() {
        refresh(notify: false)
        let names: [Notification.Name] = [.NSProcessInfoPowerStateDidChange, ProcessInfo.thermalStateDidChangeNotification]
        for name in names {
            observers.append(NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in
                MainActor.assumeIsolated { self?.refresh(notify: true) }
            })
        }
        path.pathUpdateHandler = { [weak self] path in
            let expensive = path.isExpensive
            let constrained = path.isConstrained
            Task { @MainActor in
                self?.expensive = expensive
                self?.constrained = constrained
                self?.refresh(notify: true)
            }
        }
        path.start(queue: DispatchQueue(label: "skein.power.path", qos: .utility))
    }

    deinit {
        path.cancel()
        observers.forEach(NotificationCenter.default.removeObserver)
    }

    private func refresh(notify: Bool) {
        let info = ProcessInfo.processInfo
        let updated = PowerConditions(
            lowPowerMode: info.isLowPowerModeEnabled,
            thermal: Self.level(info.thermalState),
            expensiveNetwork: expensive,
            constrainedNetwork: constrained)
        guard updated != conditions else { return }
        conditions = updated
        if notify { onChange?(updated) }
    }

    private static func level(_ state: ProcessInfo.ThermalState) -> ThermalLevel {
        switch state {
        case .nominal: return .nominal
        case .fair: return .fair
        case .serious: return .serious
        case .critical: return .critical
        @unknown default: return .serious
        }
    }
}
