# MaaEnd PlayCover Support Implementation Plan (MaaMacGui-aligned)

## 1. Goal

Make MaaEnd on macOS support PlayCover reliably for both screencap and touch/input, following the proven path used by MaaMacGui (MacPlayTools + PlayCover fork), and keep behavior consistent with existing ADB/Win32 workflows.

## 2. Current Situation and Gap

### 2.1 What already works

- MaaEnd `interface.json` already defines a `PlayCover` controller entry.
- In real usage, PlayCover can often provide screenshot stream / window monitoring.

### 2.2 Main failure pattern

- Touch/key operations fail intermittently or consistently on PlayCover.
- Task chains may fail after first scene mismatch because scene recovery input does not execute correctly.

### 2.3 Code-level gap in MaaEnd

- Go control type routing currently handles only `win32`, `wlroots`, `adb`.
- `playcover` is not mapped to an adaptor path in `agent/go-service/pkg/control`.
- This can cause unsupported control type and/or incorrect behavior in modules relying on `NewControlAdaptor`.

## 3. Reference Baseline (MaaMacGui)

Use MaaMacGui implementation behavior as baseline:

1. Set instance option `TouchMode = MacPlayTools`.
2. Connect with profile:
    - `MacSCK` (system screen capture path), or
    - `MacBGR` (optimized BGR path).
3. Connect to PlayCover tools endpoint via `host:port` (shown by PlayCover fork).
4. Handle runtime callbacks including `TouchModeNotAvailable` and `UnsupportedPlayTools`.
5. Load iOS platform-diff resources when in PlayCover mode.

## 4. Scope

### In scope

- PlayCover controller compatibility in MaaEnd runtime and go-service.
- Resource strategy for iOS/PlayCover differences.
- Verification standards and regression gates.
- Documentation for setup and troubleshooting.

### Out of scope

- Rewriting MaaFramework internals.
- Building a custom touch injector outside MaaFramework/PlayTools protocol.

## 5. Implementation Workstreams

## Workstream A: Runtime compatibility in MaaEnd Go service

### A1. Control type normalization and adaptor routing

Update `agent/go-service/pkg/control` to treat `playcover` as ADB-like for control adaptor selection.

Files:

- `agent/go-service/pkg/control/utils.go`
- `agent/go-service/pkg/control/adaptor.go`

Required changes:

- Add `CONTROL_TYPE_PLAYCOVER` constant and normalization logic.
- Parse `controller info` and fallback strings for `playcover` / `play_cover`.
- Route PlayCover to `newADBControlAdaptor(...)` in `NewControlAdaptor`.

Acceptance criteria:

- No `unsupported control type` for PlayCover in logs.
- All modules using `NewControlAdaptor` can execute with PlayCover.

### A2. Cross-module controller handling audit

Audit and patch modules that branch by controller type and currently assume only ADB/Win32/Wlroots.

Priority files:

- `agent/go-service/taskersink/aspectratio/checker.go`
- `agent/go-service/pkg/pienv/pienv.go` (if normalization helpers needed)
- Any `switch controllerType` in go-service modules.

Required changes:

- Ensure PlayCover follows correct resolution/aspect policy (usually ADB-like).
- Ensure warning UI labels show `PlayCover` explicitly.

Acceptance criteria:

- No wrong fallback branches due to unknown controller type.
- Aspect ratio checks behave consistently for PlayCover.

### A3. Diagnostics for touch pipeline

Add focused logs around touch action submission and status returns in PlayCover path.

Files:

- `agent/go-service/pkg/control/adaptor_adb.go`
- Optional: action-heavy modules that call raw `PostTouch*` directly.

Required logs:

- Action type (`touch_down/move/up/swipe`), contact id, status, key scene/task name context.
- Distinguish “post failed” vs “wait status failed”.

Acceptance criteria:

- When touch fails, logs identify exact call and return path.

---

## Workstream B: Connection mode parity with MaaMacGui path

### B1. Confirm client connection profile support in MaaEnd runtime

Target behavior should match MaaMacGui’s PlayTools flow:

- PlayCover mode uses `MacPlayTools` touch mode.
- Connect profile is `MacSCK` or `MacBGR`.

Tasks:

- Verify whether current MaaEnd client path (MXU + interface) can pass this combination.
- If not, define minimal integration point (client-side config extension or runtime option path) and coordinate with client maintainers.

Note:

- This may require changes outside this repo (PI client behavior).

Acceptance criteria:

- Confirmed, documented startup path that uses PlayTools profiles end-to-end.

### B2. Setup contract and failure messages

Document and enforce user-facing setup contract:

- Supported PlayCover fork/version matrix.
- Required permissions (screen capture / input monitoring where applicable).
- Resolution requirements (1280x720 + scale 1.0, if still required by pipelines).

Files:

- `docs/en_us/users/...` and `docs/zh_cn/users/...` (new PlayCover guide)
- Optional locale messages for clearer runtime errors.

Acceptance criteria:

- If environment is incompatible, error message tells user exactly what to fix.

---

## Workstream C: Resources and pipeline readiness for PlayCover/iOS

### C1. Resource inventory and diff mapping

Create a task-by-task inventory of nodes that are sensitive to platform rendering differences.

Directories to audit:

- `assets/resource/image/`
- `assets/resource/pipeline/`
- `assets/resource_adb/`

Deliverable:

- Mapping table: task -> node -> current template/OCR dependency -> PlayCover risk level.

### C2. iOS/PlayCover resource layer

Adopt MaaMacGui-style idea of platform-diff resource loading for iOS variants.

Candidate options:

1. Add iOS-specific templates under a platform-diff path and load conditionally.
2. Add PlayCover-specific pipeline overrides for high-risk nodes.

Recommended first pass:

- Start with nodes known to fail in PlayCover flows (scene enter/exit, common buttons, key OCR anchors).

Acceptance criteria:

- First screenshot heartbeat can hit expected node for key scenes in PlayCover runs.

### C3. Locale/resource consistency

If PlayCover users run global clients, ensure corresponding resources are fully exposed and not silently mapped to CN-only assets.

Files:

- `assets/interface.json`
- `assets/locales/interface/*.json`
- relevant resource folders

Acceptance criteria:

- Selected client/resource combination is explicit and valid.
- No hidden fallback that causes template mismatch across regions.

---

## Workstream D: Test strategy and verification standards

## D1. Verification levels (must pass in order)

### Level 0: Static and build checks

Commands:

- `pnpm check`
- `pnpm test`
- `python tools/build_and_install.py`

Pass criteria:

- Zero failures.

### Level 1: Controller smoke validation (PlayCover)

Scenarios:

1. Connect success with PlayCover controller.
2. Screencap refresh stable for 3 minutes.
3. Basic tap action works on deterministic UI element.
4. Basic swipe action works on deterministic UI element.
5. Scene exit/recovery action works (no dead-end due to missing input).

Pass criteria:

- 5/5 scenarios pass in at least 3 consecutive runs.

### Level 2: Core task regression set

Minimum task set:

- `DijiangRewards` (scene transitions heavy)
- `CreditShopping` (menu + OCR + clicks)
- `DailyRewards`
- one realtime/foreground interaction task

Pass criteria:

- Each task succeeds in 3 consecutive runs on PlayCover.
- No new failures on existing ADB and Win32 baseline runs.

### Level 3: Long-run stability

Scenario:

- Run a preset flow (e.g. DailyFull-equivalent) repeatedly for >= 20 cycles or >= 8 hours.

Pass criteria:

- No progressive touch failure.
- No controller disconnect loop.
- Failure rate within agreed threshold (target <= 5% excluding server-side/game-state nondeterminism).

## D2. Log and artifact standards

For every failed verification case, collect:

- `maa.log`
- go-service log
- on_error screenshots
- selected controller/resource config snapshot
- app version matrix (MaaEnd, MaaFramework, MXU/client, PlayCover fork)

A fix is not accepted unless a failing artifact is reproduced, fixed, and re-run with passing artifacts.

---

## Workstream E: Documentation and rollout

### E1. Developer docs

Add PlayCover-specific developer docs:

- architecture path (PlayTools mode, controller mapping)
- common failure signatures and root-cause matrix
- how to add/update PlayCover-specific resources

Suggested file:

- `docs/en_us/developers/playcover-support.md`
- `docs/zh_cn/developers/playcover-support.md`

### E2. User docs

Add user-facing setup and troubleshooting guide:

- required PlayCover fork/version
- required macOS permissions
- connection address setup
- supported/unsupported task notes

### E3. Release gate

Before marking “PlayCover supported”, require:

- all verification levels passed,
- docs merged,
- known limitations documented.

## 6. External References (for Copilot implementation)

### Repositories and code references

- MaaEnd repository

    - `assets/interface.json`
    - `agent/go-service/pkg/control/utils.go`
    - `agent/go-service/pkg/control/adaptor.go`
    - `agent/go-service/pkg/control/adaptor_adb.go`
    - `agent/go-service/taskersink/aspectratio/checker.go`

- MaaMacGui repository (baseline behavior)
    - `MeoAsstMac/Model/MAAViewModel.swift`
    - `MeoAsstMac/Core/Maa.swift`
    - `MeoAsstMac/Core/MaaMessage.swift`
    - `MeoAsstMac/Settings/ConnectionSettingsView.swift`

### Issues and context

- MaaEnd PlayCover failure case:
    - https://github.com/MaaEnd/MaaEnd/issues/1824
- MaaFramework controller capability discussion:
    - https://github.com/MaaXYZ/MaaFramework/issues/1271

### Docs

- Maa macOS + PlayTools docs:
    - https://docs.maa.plus/zh-cn/manual/device/macos.html

## 7. Milestones

- M1 (runtime compatibility): Workstream A complete, Level 1 pass.
- M2 (resource readiness): Workstream C first-pass complete, Level 2 pass.
- M3 (stability + docs): Level 3 pass and Workstream E complete.

## 8. Risk Register

1. Client-side limitations (outside this repo) block full MacPlayTools profile usage.
2. Resource mismatch across CN/Global clients causes false negatives despite correct input path.
3. PlayCover fork version drift breaks protocol compatibility.
4. Single-touch serialization constraints reduce action throughput and expose race conditions.

Mitigation:

- Lock and publish supported version matrix.
- Maintain PlayCover-specific regression suite and artifact discipline.

## 9. Definition of Done

PlayCover support is considered done only when all are true:

1. PlayCover controller is first-class in control routing and no unsupported-type failures occur.
2. Touch/click/swipe actions are reliable in smoke + core task runs.
3. No regression on existing ADB/Win32 pathways.
4. Resource strategy for PlayCover/iOS is documented and applied to high-risk tasks.
5. User/developer docs and troubleshooting matrix are published.
