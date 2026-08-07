# JM Music

[English](README-en.md)

JM Music 是一个前后端分离的在线音乐与音乐社区项目，由 Spring Boot 后端、Vue 3 用户端和 Vue 3 管理端组成。项目目前以本地开发环境为主，用户端功能较完整，管理端仍有部分页面和接口等待补齐、联调。

## 项目结构

```text
jm_music/
├── backend/               # Spring Boot API、WebSocket、定时任务
├── frontend-user/         # 面向听众的 Vue 3 + TypeScript 应用
├── frontend-management/   # Vue 3 + Element Plus 管理端
├── README.md              # 中文文档
└── README-en.md           # 英文文档
```

## 已实现功能

### 用户端

- 图形验证码、用户注册、登录、退出和基于 Token 的鉴权
- 首页轮播图、热门歌手和推荐歌单
- 歌曲、歌手、专辑、歌单和 MV 的浏览、详情与综合搜索
- 音乐播放器、歌词、播放队列、播放模式、歌曲下载和 MV 播放
- 热门榜、飙升榜和新歌榜
- 创建、编辑和删除个人歌单，以及添加或移除歌单歌曲
- 收藏歌曲/歌单、关注用户/歌手、粉丝与关注列表
- 评论、回复和点赞
- 个人资料、头像、密码和隐私设置
- 收听记录、每日收听时长、常听歌手和歌曲排行
- 基于原生 WebSocket 的私信、图片消息、已读状态、在线状态和消息撤回
- 用户反馈的创建、查看、编辑和删除
- 简体中文与英文界面

### 后端

- `/api/user/**` 用户接口、`/api/admin/**` 管理接口和 `/common/**` 公共接口
- Spring Security 无状态鉴权，登录状态和部分排行榜/互动数据存储在 Redis
- MyBatis-Plus、XML Mapper、逻辑删除和分页
- MinIO 文件上传与访问，覆盖头像、封面、音频、歌词、MV、聊天图片和轮播图
- `/ws` 原生 WebSocket 私信通道
- 歌曲、歌单和 MV 播放量归档，以及轮播图清理等定时任务
- 敏感词过滤、音频元数据读取和 MV 封面处理

### 管理端当前状态

- 已有验证码登录界面、概览卡片、歌手列表、新增和编辑页面
- 歌曲与专辑页面目前仅为占位页面
- 后端已经包含用户、歌曲、歌手、专辑、歌单、MV、轮播图、反馈、类型和数据看板等管理 API
- 管理端尚未与当前后端完全对齐：部分请求使用 `/admin/**`，后端实际管理接口使用 `/api/admin/**`；管理端发送 `Authorization` 请求头，后端当前读取 `token` 请求头；当前后端也没有与管理端 `/admin/auth/login` 对应的控制器。因此管理端不能按现状完整联调

## 技术栈

| 模块 | 主要技术 |
| --- | --- |
| 后端 | Java 17、Spring Boot 3.0.6、Spring Security、MyBatis-Plus 3.5.5、MySQL、Redis、Druid、MinIO、WebSocket、JavaCV |
| 用户端 | Vue 3.5、TypeScript、Vite 6、Pinia、Vue Router、Vue I18n、Howler、UnoCSS、Swiper、Axios |
| 管理端 | Vue 3.5、TypeScript、Vite 6、Element Plus、Vue Router、Axios |

## 运行要求

- JDK 17
- Maven 3.8 或更高版本
- Node.js 20 或更高版本
- pnpm（用户端）和 npm（管理端）
- MySQL 8
- Redis
- MinIO

> 仓库当前不包含建表、迁移或种子 SQL。后端启动前必须自行准备与实体和 Mapper 匹配的 `jm_music` 数据库结构；仅创建空数据库无法正常运行完整功能。

## 本地运行

### 1. 配置基础服务

编辑 `backend/src/main/resources/application-dev.yml`，替换以下开发环境配置：

- `spring.datasource.url`、`username`、`password`
- `spring.data.redis.host`、`port`、`database`
- `minio.endpoint`、`accessKey`、`secretKey`

`backend/src/main/resources/application.yml` 当前默认启用 `dev` Profile，后端端口为 `8082`。配置文件中保存的是原开发环境的内网地址和示例凭据，请勿直接用于公共或生产环境。

MinIO 存储桶会在首次上传对应资源时由后端创建。当前代码还会为新建存储桶设置公开读取策略，部署前应根据实际隐私需求复核该行为。

### 2. 启动后端

```bash
cd backend
mvn spring-boot:run
```

- API 默认地址：`http://localhost:8082`
- WebSocket 默认地址：`ws://localhost:8082/ws`

### 3. 启动用户端

开发环境接口地址位于 `frontend-user/.env.development`。

```bash
cd frontend-user
pnpm install
pnpm dev
```

Vite 默认地址通常为 `http://localhost:5173`。

### 4. 启动管理端

管理端 API 地址目前硬编码在 `frontend-management/src/utils/request.ts`，默认指向 `http://localhost:8082`。由于上述接口契约尚未对齐，启动后可以查看界面，但需要先完成管理端与后端联调才能正常使用全部功能。

```bash
cd frontend-management
npm install
npm run dev -- --port 5174
```

这里显式使用 `5174`，以避免与同时运行的用户端冲突。

## 构建与检查

```bash
# 后端测试与打包
cd backend
mvn clean package

# 用户端类型检查与生产构建
cd frontend-user
pnpm build

# 管理端类型检查与生产构建
cd frontend-management
npm run build
```

后端测试或启动会依赖已配置的 MySQL、Redis 和 MinIO。若只需要生成 JAR 且测试环境尚未准备，可使用 `mvn clean package -DskipTests`。

## 配置说明

- 用户端开发配置：`frontend-user/.env.development`
- 用户端生产配置：`frontend-user/.env.production`
- 后端通用配置：`backend/src/main/resources/application.yml`
- 后端开发配置：`backend/src/main/resources/application-dev.yml`
- 后端生产配置：`backend/src/main/resources/application-prod.yml`

用户端生产配置当前将 HTTP API/资源地址设为 `127.0.0.1:8081`，WebSocket 地址仍为 `localhost:8082`。生产构建前必须改为实际部署地址，并同步检查 CORS、WebSocket Origin、MinIO 地址和存储桶访问策略。

## 已知限制

- 仓库没有数据库初始化脚本或演示数据
- 管理端与后端的登录、路由前缀和 Token 请求头尚未统一
- 管理端歌曲、专辑页面尚未实现，歌手删除操作也仅输出日志
- 开发和生产配置中仍有环境相关的地址与凭据，应迁移到安全的外部配置或环境变量
- 仓库当前未提供 Docker Compose、自动化部署配置或 License 文件
