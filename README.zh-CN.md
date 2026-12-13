# JM Music 本地开发版

[English](README.md) · [开发方案](GO_REACT_REBUILD_PLAN.md) · [阶段验收及待办](docs/milestones.md)

当前分支包含 Go + React 的 [M3–M5 开发预览和验收清单](docs/milestones.md)，旧 Java/Vue 代码保存在 `e57d125`。[离线迁移工具](docs/offline-rehearsal.md)仅用合成快照演练，尚未导入真实历史数据。仅用于本机开发，不要开放公网访问。

## 启动

准备 Go 1.27.5+、Node.js 24、pnpm 11.10.0、Docker Compose v2+、Bash、Make、Python 3.10+ 和 OpenSSL。先启动 Docker，在仓库根目录运行：

```sh
make bootstrap
make dev
```

首次初始化会创建本地 `.env`、启动依赖、应用迁移并生成测试账号和原创示例媒体。重复初始化不会覆盖已有账号密码；保留 `.env`，不要提交到 Git。

| 站点（请使用原地址） | 账号 | 在 `.env` 中查看密码 |
|---|---|---|
| [管理端](http://localhost:5174) | `admin` | `ADMIN_PASSWORD` |
| [用户端](http://127.0.0.1:5173) | `listener` | `LISTENER_PASSWORD` |
| 用户端第二个测试账号 | `second` | `SECOND_PASSWORD` |
| 管理端只读账号 | `auditor` | `AUDITOR_PASSWORD` |

升级本地旧环境需重新执行 `make bootstrap`，以初始化新增账号和数据表。使用两个独立浏览器会话测试社区，两端都需先填写昵称并主动公开资料，接收方还要开启私信。管理员通过「运营管理」查看概览、管理曲目和用户、回复反馈、处理评论、重试失败任务及查看审计记录。

1. 管理端点击语言图标可切换中文。在新建歌曲区域添加歌手、专辑，填写歌名，上传 `.local/sample/` 下的 `orbit.wav`、`orbit.png` 和可选的 `orbit.lrc`。创建草稿，试听后发布。
2. 用户端搜索该曲目并播放。点击底栏封面展开歌词，点击带时间轴的歌词可跳转。切歌按钮右侧可切换列表循环、单曲循环和随机播放。刷新后恢复队列和模式但不自动播放；随机播放历史仅保留在当前页面会话中。
3. `Ctrl+C` 停止本地开发服务，`make stop` 停止容器并保留数据。重新启动前运行 `make bootstrap`。Go 代码修改后重启 `make dev`。

## 验证

`make check` 检查代码并构建。服务运行期间，`make smoke` 执行接口和存储检查，`make e2e` 使用已安装的 Google Chrome 执行双端浏览器测试。测试会创建歌曲、收听记录、评论和消息，修改测试账号的队列及资料可见性，并短暂禁用和重新启用 `second`，导致其原会话失效，只能在独立的本地测试数据上执行。
