# PlayCover 使用指南

本文说明 MaaEnd 在 macOS 上使用 PlayCover 的当前接入方式。

## 这条路径要求什么

| 项目          | 要求                                                                                            |
| ------------- | ----------------------------------------------------------------------------------------------- |
| 支持的 fork   | `hguandl/PlayCover` Maa fork                                                                    |
| 支持的版本    | `v3.0.0.maa.1` 及之后的 `v3.x.x.maa.*` 版本，且启动后标题栏必须显示 `[localhost:port]`          |
| 不支持的构建  | 原版上游 PlayCover、非 MAA fork，或任何不能暴露 PlayTools 端点的 fork/build                     |
| MaaEnd 客户端 | 需要能选择 `PlayCover`，并设置 `TouchMode = MacPlayTools`，连接 profile 为 `MacSCK` 或 `MacBGR` |
| 游戏窗口      | 对依赖移动端精确分辨率的任务，建议保持精确 `1280x720`、缩放 `1.0`                               |
| 窗口状态      | 使用 macOS 截图路径时，不要最小化窗口、切到别的桌面，或被其它窗口遮挡                           |

## 配置步骤

1. 安装受支持的 `hguandl/PlayCover` Maa fork 版本（`v3.0.0.maa.1` 或更新的 `v3.x.x.maa.*`）。
2. 将游戏安装到 PlayCover 中。
3. 在 PlayCover 里启用所需绕过/MaaTools 选项，确保启动后标题栏能显示 `[localhost:port]`。
4. 先启动一次游戏，确认标题栏中已经出现 PlayTools 端点。
5. 在 MaaEnd 客户端中：
    1. 选择 `PlayCover` 控制器
    2. 触控模式设置为 `MacPlayTools`
    3. 连接 profile 选择 `MacSCK` 或 `MacBGR`
    4. 连接地址填写标题栏中的 `[localhost:port]`
6. 对依赖移动端精确分辨率的任务，请在运行前把窗口调整到精确 `1280x720`。

## 必需的 macOS 权限

在怀疑任务逻辑之前，先确认这些权限已经授予：

| 权限                   | 建议授予对象                                              | 作用                                                |
| ---------------------- | --------------------------------------------------------- | --------------------------------------------------- |
| 屏幕录制               | PlayCover，以及负责 macOS 截图的 MaaEnd 客户端/启动器     | 没有它时，`MacSCK` / `MacBGR` 往往拿不到稳定画面    |
| 辅助功能               | 如果 macOS 有提示，就给 PlayCover 和 MaaEnd 客户端/启动器 | 没有它时，系统可能直接拦截自动输入转发              |
| 输入监控（若系统提示） | 如果 macOS 有提示，就给 PlayCover 和 MaaEnd 客户端/启动器 | 缺失时常见现象是“能连上，但点击/滑动提交后没有完成” |

如果你之前点掉过系统授权弹窗，请到 **系统设置 -> 隐私与安全性** 里重新补齐以上权限，再重新启动相关程序。

## 建议优先验证的任务

当前仓库侧 PlayCover 支持优先覆盖以下任务：

| 任务                    | 建议                                 |
| ----------------------- | ------------------------------------ |
| `DijiangRewards`        | 推荐作为第一批验证目标               |
| `CreditShopping`        | 推荐作为第一批验证目标               |
| `DailyRewards`          | 推荐作为第一批验证目标               |
| `EnvironmentMonitoring` | 已纳入第一版移动端布局支持           |
| `AutoEssence`           | 在布局与现有 Android 路径一致时支持  |
| `RealTimeTask`          | 已开放，但长时间运行前请先做冒烟测试 |

如果某个任务在界面里仍然是 PC-only，请把它视为尚未正式声明支持 PlayCover。

在 `DailyRewards` 中，额外的活跃度辅助项 `DailyTaskUpgradeWeapon`、`DailyTaskCreation`、`DailyTaskAssemble` 在本轮 PlayCover 支持里仍保持隐藏。

## `MacSCK` 和 `MacBGR` 怎么选

- `MacSCK`：系统截图路径；如果你想尽量贴近 MaaMacGui 的基线方案，先从它开始
- `MacBGR`：优化过的 BGR 路径；如果截图流不稳定，可以改试它

无论哪一种，触控模式都应保持 `MacPlayTools`。

## 常见问题

| 问题                                                  | 常见原因                                                               | 处理方式                                                 |
| ----------------------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------------- |
| 标题栏没有 `[localhost:port]`                         | PlayCover fork 不对，或 MaaTools / PlayTools 没开                      | 检查 PlayCover fork 及其设置                             |
| 出现 `TouchModeNotAvailable` / `UnsupportedPlayTools` | 客户端没有使用 `MacPlayTools`，或 PlayCover 构建没有正确暴露 PlayTools | 切换到 `MacPlayTools`，确认 fork/build 后重启            |
| 能连上但点击/滑动没有反应                             | 地址错误、权限缺失，或 PlayTools 端点异常                              | 重新检查地址、权限和 PlayCover 设置                      |
| MaaEnd 警告必须精确 `1280x720`                        | 当前窗口不是受支持的移动端精确分辨率                                   | 将 PlayCover / 游戏窗口调整为精确 `1280x720`，缩放 `1.0` |
| 第一次点击成功，但后面场景对不上                      | 某个界面的资源层仍有差异                                               | 导出日志、保留 `on_error/` 截图并反馈具体场景            |

## 反馈 PlayCover 问题时请附带

- 导出的 `MaaEnd-logs-*.zip`
- `go-service.log`
- `on_error/` 里的失败截图
- 当前控制器、触控模式、连接 profile
- 版本矩阵：MaaEnd、MaaFramework、客户端、PlayCover fork
