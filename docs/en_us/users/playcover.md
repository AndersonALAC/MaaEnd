# PlayCover guide

This guide covers the current MaaEnd PlayCover setup for macOS.

## What this path expects

| Item              | Requirement                                                                                                                                 |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Supported fork    | `hguandl/PlayCover` Maa fork                                                                                                                |
| Supported version | `v3.0.0.maa.1` or newer `v3.x.x.maa.*` release that exposes MaaTools / PlayTools and shows `[localhost:port]` in the title bar after launch |
| Unsupported build | Plain upstream PlayCover builds, non-MAA forks, or any fork/build that does not expose the PlayTools endpoint                               |
| MaaEnd client     | A client that can select `PlayCover`, set `TouchMode = MacPlayTools`, and use `MacSCK` or `MacBGR`                                          |
| Game window       | Keep it at exact `1280x720` with scale `1.0` for tasks that require the mobile exact-resolution path                                        |
| Window state      | Do not minimize the window, move it to another desktop, or cover it when using macOS screencap paths                                        |

## Setup steps

1. Install a supported `hguandl/PlayCover` Maa fork release (`v3.0.0.maa.1` or newer `v3.x.x.maa.*`).
2. Install the game into PlayCover.
3. In PlayCover, enable the required bypass / MaaTools options so the game title shows `[localhost:port]` after launch.
4. Start the game once and confirm the title bar contains the PlayTools endpoint.
5. In the MaaEnd client:
    1. choose the `PlayCover` controller
    2. set touch mode to `MacPlayTools`
    3. choose `MacSCK` or `MacBGR`
    4. fill the connection address with the exact `[localhost:port]` value
6. Keep the game at exact `1280x720` before running tasks that depend on the mobile exact-resolution profile.

## Required macOS permissions

Grant the following permissions before blaming task logic:

| Permission                     | Apply to                                                       | Why it matters                                                              |
| ------------------------------ | -------------------------------------------------------------- | --------------------------------------------------------------------------- |
| Screen Recording               | PlayCover and the MaaEnd client/launcher using macOS screencap | `MacSCK` / `MacBGR` cannot produce stable frames without it                 |
| Accessibility                  | PlayCover and the MaaEnd client/launcher if macOS prompts      | macOS may block automated input forwarding without it                       |
| Input Monitoring (if prompted) | PlayCover and the MaaEnd client/launcher if macOS prompts      | missing input-monitoring permission can make taps/swipes fail after connect |

If macOS permission prompts appeared earlier and were dismissed, re-open **System Settings -> Privacy & Security** and grant the permissions above before retrying.

## Recommended first-pass tasks

The current repo-side PlayCover support is focused on the following tasks first:

| Task                    | Status                                                              |
| ----------------------- | ------------------------------------------------------------------- |
| `DijiangRewards`        | Recommended first validation target                                 |
| `CreditShopping`        | Recommended first validation target                                 |
| `DailyRewards`          | Recommended first validation target                                 |
| `EnvironmentMonitoring` | Supported in the first mobile-layout pass                           |
| `AutoEssence`           | Supported where the mobile layout matches the existing Android path |
| `RealTimeTask`          | Enabled, but run a smoke test first before long sessions            |

If a task is still exposed as PC-only in the interface, treat it as not officially PlayCover-ready yet.

Inside `DailyRewards`, the extra activity-farming helpers `DailyTaskUpgradeWeapon`, `DailyTaskCreation`, and `DailyTaskAssemble` stay hidden on PlayCover in this first pass.

## `MacSCK` vs `MacBGR`

- `MacSCK`: system screen capture path; start here if you want the closest MaaMacGui-aligned setup
- `MacBGR`: alternative optimized BGR path; try this if the screencap path is unstable

Keep `MacPlayTools` as the touch mode in both cases.

## Common problems

| Problem                                                  | Likely cause                                                                                       | What to do                                                           |
| -------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| No `[localhost:port]` in the title bar                   | Wrong PlayCover build or MaaTools / PlayTools not enabled                                          | Recheck the PlayCover fork and its settings                          |
| `TouchModeNotAvailable` / `UnsupportedPlayTools`         | The client is not using `MacPlayTools`, or the PlayCover build does not expose PlayTools correctly | Switch to `MacPlayTools`, verify the fork/build, and relaunch        |
| Connects but taps or swipes do nothing                   | Wrong address, missing permissions, or PlayTools endpoint problem                                  | Recheck the address, permissions, and PlayCover settings             |
| MaaEnd warns that exact `1280x720` is required           | The window is not at the supported mobile exact resolution                                         | Set PlayCover/game window to exact `1280x720`, scale `1.0`           |
| The first click works but the task later loses the scene | Resource mismatch on a specific screen                                                             | Export logs, keep on-error screenshots, and report the failing scene |

## When reporting a PlayCover issue

Please attach:

- exported `MaaEnd-logs-*.zip`
- `go-service.log`
- failing screenshots from `on_error/`
- the selected controller, touch mode, and profile
- version matrix: MaaEnd, MaaFramework, client, PlayCover fork
