# PlayCover support

This document explains the current MaaEnd PlayCover path, how it aligns with MaaMacGui, which resource layers are loaded, and what still requires manual macOS verification.

## Runtime path

The current repo-side PlayCover support is split into three layers:

| Layer         | Path                                                                       | What it does                                                                                                                                                 |
| ------------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Interface     | `assets/interface.json`                                                    | Declares the `PlayCover` controller and mounts `resource_adb` + `resource_playcover`                                                                         |
| Go runtime    | `agent/go-service/pkg/control/`, `taskersink/aspectratio/`, `map-tracker/` | Normalizes `playcover` / `play_cover`, routes PlayCover to the ADB-like adaptor, applies exact-resolution checks, and reuses the mobile minimap crop profile |
| Resource diff | `assets/resource_playcover/`                                               | First-pass PlayCover override layer for high-risk mobile scenes and buttons                                                                                  |

The intended startup contract is the same as MaaMacGui:

1. The client selects the `PlayCover` controller.
2. The client uses `TouchMode = MacPlayTools`.
3. The client connects with profile `MacSCK` or `MacBGR`.
4. The connection address is the PlayCover tools endpoint shown as `[localhost:port]` in the title bar.

This repository does **not** force client-side touch mode or profile selection by itself. Repo-side support assumes the PI/MXU client passes the PlayTools-compatible startup combination above.

## Current Go-side behavior

### Controller normalization and routing

- `pkg/control/utils.go` treats `PlayCover`, `playcover`, and `play_cover` as the canonical `playcover` control type.
- `pkg/control/adaptor.go` routes `playcover` to `newADBControlAdaptor(...)`.
- `taskersink/aspectratio/checker.go` treats PlayCover as an ADB-like exact-resolution controller and displays it as `PlayCover` in warnings.
- `map-tracker/infer.go` uses the same minimap/pointer crop profile for PlayCover as for ADB.

### Touch diagnostics

`pkg/control/adaptor_adb.go` now logs every posted touch/key action with:

- operation name (`touch_down`, `touch_up`, `swipe`, `key_type`, etc.)
- task name (when available from `ctx.GetTaskJob().GetDetail()`)
- submitted status
- final status
- failure stage: `post` or `wait`

This is important for PlayCover because the common failure mode is not “recognition failed”, but “the touch pipeline submitted or waited unsuccessfully”.

## Resource loading strategy

PlayCover now loads resources in this order:

1. `assets/resource`
2. `assets/resource_adb`
3. `assets/resource_playcover`

Why this order:

- `resource` keeps the main project baseline.
- `resource_adb` provides the existing mobile-layout adaptation already used for Android.
- `resource_playcover` is the explicit iOS/PlayTools override layer, matching the same “platform-diff” idea used by MaaMacGui.

The first pass keeps `resource_playcover` intentionally narrow and only overrides high-risk directories:

- `pipeline/Common/Button/`
- `pipeline/SceneManager/`
- `pipeline/CreditShopping/`
- `pipeline/DijiangRewards/`

When adding a new PlayCover fix, prefer this order:

1. Reuse an existing mobile node from `resource_adb` if the scene layout is the same.
2. Add a PlayCover-only pipeline override under `resource_playcover` if the scene is iOS-specific.
3. Add PlayCover-only images only when the existing mobile template is proven insufficient.

## High-risk inventory

The following tasks/nodes are the first-pass PlayCover risk inventory used by this implementation.

| Task / surface          | Key nodes or resources                                                                                             | Main dependency                              | Risk        | Current source                                                     |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------ | -------------------------------------------- | ----------- | ------------------------------------------------------------------ |
| `DijiangRewards`        | `DijiangRewards/MainFlow.json`, `Navigation.json`, `ReceptionRoom.json`, `RecoveryEmotion.json`, `Template/*.json` | Scene entry/exit, clue flow, popup buttons   | High        | `resource_playcover` pipeline overriding mobile path               |
| `CreditShopping`        | `CreditShopping/Shopping.json`, `Item.json`, `Common/Button/CloseRewardsButton.json`                               | Tab entry, OCR anchors, reward close buttons | High        | `resource_playcover` pipeline + shared mobile images               |
| `DailyRewards`          | `DailyRewards.json`, `DailyRewards/ClaimDeliveryJobs.json`, `Common/Button/CloseRewardsButton.json`                | Reward popups and delivery claim button      | Medium-high | Base pipeline + `resource_adb` images + PlayCover button overrides |
| `EnvironmentMonitoring` | `Common/Button/EnvironmentMonitoringButton.json`, `ShutterButton.json`                                             | Camera entry and shutter UI                  | Medium      | `resource_adb` mobile templates and PlayCover button overrides     |
| `RealTimeTask`          | `pkg/control/adaptor_adb.go`, `map-tracker/infer.go`                                                               | Realtime touch recovery and minimap tracking | Medium      | Go-side ADB-like path; manual smoke validation required            |

## Task exposure policy

PlayCover is intentionally exposed only where the repo now has one of these:

- existing mobile resources (`resource_adb`)
- new PlayCover resource overrides (`resource_playcover`)
- or explicit ADB-like Go control support

Current task/interface updates:

- `DijiangRewards` is directly exposed to `PlayCover`
- `CreditShopping` is directly exposed to `PlayCover`
- `DailyRewards` option gates now allow `PlayCover`
- `EnvironmentMonitoring` allows `PlayCover`
- `AutoEssence` allows `PlayCover`
- `RealTimeTask` allows `PlayCover`

PlayCover is **not** exposed on every nested `DailyRewards` helper:

- `DailyTaskUpgradeWeapon`
- `DailyTaskCreation`
- `DailyTaskAssemble`

These three activity-farming helpers stay hidden on `PlayCover` until they get their own PlayCover validation and resource audit.

Tasks that are still PC-only in `assets/tasks/*.json` should be treated as **not yet declared PlayCover-ready**, even if some internal Go logic now understands PlayCover.

## Failure signatures

| Symptom                                           | Likely cause                                                          | Where to look                        | Fix                                                               |
| ------------------------------------------------- | --------------------------------------------------------------------- | ------------------------------------ | ----------------------------------------------------------------- |
| `unsupported control type: PlayCover`             | Controller normalization/routing regression                           | `maa.log`, `go-service.log`          | Check `pkg/control/utils.go` and `adaptor.go`                     |
| Resolution warning says exact `1280x720` required | PlayCover window is not at the supported exact mobile size            | `go-service` aspect-ratio warning    | Set PlayCover/game window to exact `1280x720` and scale `1.0`     |
| Touch logs fail at stage `post`                   | PlayTools endpoint not ready or the client posted an unsupported path | `go-service.log` control action logs | Verify PlayCover fork, MaaTools/PlayTools enablement, and address |
| Touch logs fail at stage `wait`                   | Submission succeeded but completion status failed                     | `go-service.log` control action logs | Recheck permissions, PlayCover tool build, and touch mode/profile |
| First scene heartbeat misses expected node        | Resource mismatch between desktop/mobile/iOS layout                   | `maa.log`, `on_error/` screenshots   | Add/update `resource_playcover` override or image template        |

## Verification checklist

### Repository checks

Run the existing repository commands in order:

1. `pnpm check`
2. `pnpm test`
3. `python tools\build_and_install.py`

### Manual macOS PlayCover smoke checks

These still require a real macOS PlayCover environment:

1. Connect successfully with the `PlayCover` controller.
2. Keep screencap stable for at least 3 minutes.
3. Verify one deterministic tap.
4. Verify one deterministic swipe.
5. Verify scene recovery input after a mismatch.
6. Run `DijiangRewards`, `CreditShopping`, `DailyRewards`, and one foreground/realtime task for 3 consecutive passes.

When filing follow-up issues, always attach:

- `MaaEnd-logs-*.zip`
- `go-service.log`
- `on_error/` screenshots
- selected controller/resource config
- version matrix: MaaEnd / MaaFramework / client / PlayCover fork
