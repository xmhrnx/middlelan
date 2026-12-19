import CoreGraphics
import Foundation

// Window titles require Screen Recording permission. PID and layer don't.
func hasWindow(_ pid: Int32) -> Bool {
    let windows = CGWindowListCopyWindowInfo(.optionOnScreenOnly, kCGNullWindowID)
    guard let list = windows as? [[String: Any]] else { return false }
    return list.contains {
        ($0[kCGWindowOwnerPID as String] as? Int32) == pid &&
        ($0[kCGWindowLayer as String] as? Int) == 0
    }
}

func checkLaunch() throws -> Bool {
    let app = Process()
    app.executableURL = URL(fileURLWithPath: "dist/macos/MiddleMan.app/Contents/MacOS/MiddleMan")
    try app.run()
    defer {
        if app.isRunning { app.terminate() }
        app.waitUntilExit()
    }

    // Keep observing for two seconds after the window first appears.
    var visible = 0
    for _ in 0..<120 {
        if !app.isRunning {
            print("MiddleMan exited during startup (status \(app.terminationStatus)).")
            return false
        }
        visible = hasWindow(app.processIdentifier) ? visible + 1 : 0
        if visible >= 9 { return true }
        Thread.sleep(forTimeInterval: 0.25)
    }
    print("MiddleMan did not keep a visible window open within 30 seconds.")
    return false
}

let launched = try checkLaunch()
if !launched { exit(1) }
