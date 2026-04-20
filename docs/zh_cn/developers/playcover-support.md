# PlayCover 支持说明

本文说明 MaaEnd 当前的 PlayCover 路径、与 MaaMacGui 对齐的方式、资源层级的加载顺序，以及哪些环节仍需要真实 macOS 环境人工验证。

## 运行时路径

当前仓库内的 PlayCover 支持分成三层：

| 层级       | 路径                                                                       | 作用                                                                                                                   |
| ---------- | -------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| Interface  | `assets/interface.json`                                                    | 声明 `PlayCover` 控制器，并挂载 `resource_adb` + `resource_playcover`                                                  |
| Go 运行时  | `agent/go-service/pkg/control/`、`taskersink/aspectratio/`、`map-tracker/` | 归一化 `playcover` / `play_cover`，把 PlayCover 路由到 ADB-like 适配器，执行精确分辨率检查，并复用移动端小地图裁剪参数 |
| 资源差异层 | `assets/resource_playcover/`                                               | 第一版 PlayCover 高风险场景与按钮覆盖层                                                                                |

目标启动契约与 MaaMacGui 一致：

1. 客户端选择 `PlayCover` 控制器。
2. 客户端设置 `TouchMode = MacPlayTools`。
3. 客户端使用 `MacSCK` 或 `MacBGR` 连接配置。
4. 连接地址填写 PlayCover 标题栏显示的 `[localhost:port]`。

本仓库本身**不会**强制客户端设置触控模式或 profile；仓库侧支持默认假设 PI/MXU 客户端已经传入上述 PlayTools 兼容组合。

## 当前 Go 侧行为

### 控制器归一化与路由

- `pkg/control/utils.go` 会把 `PlayCover`、`playcover`、`play_cover` 统一归一化为 `playcover`
- `pkg/control/adaptor.go` 会把 `playcover` 路由到 `newADBControlAdaptor(...)`
- `taskersink/aspectratio/checker.go` 会把 PlayCover 当作 ADB-like 精确分辨率控制器处理，并在警告里显示为 `PlayCover`
- `map-tracker/infer.go` 会让 PlayCover 使用与 ADB 相同的小地图/朝向指针裁剪参数

### 触摸诊断日志

`pkg/control/adaptor_adb.go` 现在会为每个触摸/按键动作记录：

- 动作名（`touch_down`、`touch_up`、`swipe`、`key_type` 等）
- 任务名（若能从 `ctx.GetTaskJob().GetDetail()` 取到）
- 提交阶段状态
- 等待完成后的最终状态
- 失败阶段：`post` 或 `wait`

这对 PlayCover 很关键，因为常见故障并不是“识别失败”，而是“触摸动作提交失败”或“等待状态失败”。

## 资源加载策略

PlayCover 当前按以下顺序加载资源：

1. `assets/resource`
2. `assets/resource_adb`
3. `assets/resource_playcover`

这样设计的原因：

- `resource` 负责主项目的基础资源
- `resource_adb` 负责现有安卓/移动端布局差异
- `resource_playcover` 负责显式 iOS/PlayTools 差异层，对齐 MaaMacGui 的 platform-diff 思路

第一版 `resource_playcover` 刻意只覆盖高风险目录：

- `pipeline/Common/Button/`
- `pipeline/SceneManager/`
- `pipeline/CreditShopping/`
- `pipeline/DijiangRewards/`

后续新增 PlayCover 修复时，建议优先级如下：

1. 如果布局与现有移动端一致，优先复用 `resource_adb` 节点
2. 如果是 iOS/PlayCover 特有差异，再在 `resource_playcover` 下加覆盖
3. 只有当现有移动端模板明确不够用时，才新增 PlayCover 专属图片资源

## 高风险清单

下表是本次实现使用的第一版 PlayCover 风险清单。

| 任务 / 场景             | 关键节点或资源                                                                                                     | 主要依赖                         | 风险等级 | 当前来源                                                 |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------ | -------------------------------- | -------- | -------------------------------------------------------- |
| `DijiangRewards`        | `DijiangRewards/MainFlow.json`、`Navigation.json`、`ReceptionRoom.json`、`RecoveryEmotion.json`、`Template/*.json` | 场景进出、线索流程、弹窗按钮     | 高       | `resource_playcover` 覆盖移动端路径                      |
| `CreditShopping`        | `CreditShopping/Shopping.json`、`Item.json`、`Common/Button/CloseRewardsButton.json`                               | 页签进入、OCR 锚点、奖励关闭按钮 | 高       | `resource_playcover` pipeline + 共享移动端图片           |
| `DailyRewards`          | `DailyRewards.json`、`DailyRewards/ClaimDeliveryJobs.json`、`Common/Button/CloseRewardsButton.json`                | 奖励弹窗与转交委托领取按钮       | 中高     | 基础 pipeline + `resource_adb` 图片 + PlayCover 按钮覆盖 |
| `EnvironmentMonitoring` | `Common/Button/EnvironmentMonitoringButton.json`、`ShutterButton.json`                                             | 相机入口与快门 UI                | 中       | `resource_adb` 移动端模板 + PlayCover 按钮覆盖           |
| `RealTimeTask`          | `pkg/control/adaptor_adb.go`、`map-tracker/infer.go`                                                               | 实时触摸恢复与小地图追踪         | 中       | Go 侧 ADB-like 路径；仍需人工冒烟验证                    |

## 任务暴露策略

PlayCover 只在以下前提满足时才对外暴露：

- 已有移动端资源（`resource_adb`）
- 已补 PlayCover 资源覆盖（`resource_playcover`）
- 或已明确补齐 ADB-like 的 Go 控制路径

当前已更新的任务/选项：

- `DijiangRewards` 已直接对 `PlayCover` 暴露
- `CreditShopping` 已直接对 `PlayCover` 暴露
- `DailyRewards` 的选项白名单允许 `PlayCover`
- `EnvironmentMonitoring` 允许 `PlayCover`
- `AutoEssence` 允许 `PlayCover`
- `RealTimeTask` 允许 `PlayCover`

但 `DailyRewards` 里并不会把所有嵌套辅助项都开放给 `PlayCover`：

- `DailyTaskUpgradeWeapon`
- `DailyTaskCreation`
- `DailyTaskAssemble`

这三个“顺带刷活跃度”的辅助项仍对 `PlayCover` 隐藏，等待独立的 PlayCover 验证和资源审计后再决定是否开放。

仍然保留 PC-only 的 `assets/tasks/*.json` 任务，应视为**尚未正式声明支持 PlayCover**，即使部分底层 Go 逻辑已经理解 `PlayCover`。

## 常见故障特征

| 现象                                             | 常见原因                                           | 看哪里                                    | 处理方式                                                           |
| ------------------------------------------------ | -------------------------------------------------- | ----------------------------------------- | ------------------------------------------------------------------ |
| 日志里出现 `unsupported control type: PlayCover` | 控制器归一化或路由回退了                           | `maa.log`、`go-service.log`               | 检查 `pkg/control/utils.go` 和 `adaptor.go`                        |
| 分辨率警告要求精确 `1280x720`                    | PlayCover 窗口不是受支持的精确移动端尺寸           | `go-service` 分辨率警告                   | 将 PlayCover / 游戏窗口调整到精确 `1280x720`，缩放 `1.0`           |
| 触摸日志失败阶段是 `post`                        | PlayTools 端点未就绪，或客户端走了不支持的提交路径 | `go-service.log` 中的 control action 日志 | 检查 PlayCover fork、MaaTools/PlayTools 是否启用、连接地址是否正确 |
| 触摸日志失败阶段是 `wait`                        | 提交成功但等待完成状态失败                         | `go-service.log` 中的 control action 日志 | 检查权限、PlayCover 工具版本、触控模式和 profile                   |
| 首次心跳就命不中场景                             | 桌面/移动端/iOS 资源层不匹配                       | `maa.log`、`on_error/` 截图               | 补 `resource_playcover` 覆盖或新增模板                             |

## 验证清单

### 仓库内检查

按顺序运行现有命令：

1. `pnpm check`
2. `pnpm test`
3. `python tools\build_and_install.py`

### macOS PlayCover 人工冒烟

以下项目仍需要真实 macOS PlayCover 环境验证：

1. `PlayCover` 控制器连接成功
2. 截图流连续稳定至少 3 分钟
3. 一个确定性的点击动作成功
4. 一个确定性的滑动动作成功
5. 场景失配后的恢复输入成功
6. `DijiangRewards`、`CreditShopping`、`DailyRewards`、以及一个前台/实时任务连续 3 次通过

后续提交问题时请一并附上：

- `MaaEnd-logs-*.zip`
- `go-service.log`
- `on_error/` 截图
- 当前控制器 / 资源配置
- 版本矩阵：MaaEnd / MaaFramework / 客户端 / PlayCover fork
