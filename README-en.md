# JM Music

[简体中文](README.md)

JM Music is a separated frontend/backend online music and community project. It consists of a Spring Boot service, a Vue 3 listener-facing application, and a Vue 3 administration application. The project currently targets local development: the user application is relatively complete, while parts of the administration application still need implementation and API integration.

## Repository structure

```text
jm_music/
├── backend/               # Spring Boot APIs, WebSocket, and scheduled jobs
├── frontend-user/         # Listener-facing Vue 3 + TypeScript application
├── frontend-management/   # Vue 3 + Element Plus administration application
├── README.md              # Chinese documentation
└── README-en.md           # English documentation
```

## Implemented features

### User application

- CAPTCHA, registration, login, logout, and token-based authentication
- Home carousel, popular singers, and recommended playlists
- Browsing, detail pages, and combined search for songs, singers, albums, playlists, and MVs
- Audio player, lyrics, play queue, play modes, song downloads, and MV playback
- Hot, rising, and new-song charts
- Personal playlist creation, editing, deletion, and song management
- Song/playlist favorites, user/singer follows, and follower/following lists
- Comments, replies, and likes
- Profile, avatar, password, and privacy settings
- Listening records, daily listening time, top singers, and personal song rankings
- Native WebSocket private messaging with images, read status, presence, and message recall
- Feedback creation, viewing, editing, and deletion
- Simplified Chinese and English UI

### Backend

- User APIs under `/api/user/**`, administration APIs under `/api/admin/**`, and shared APIs under `/common/**`
- Stateless Spring Security authentication, with login sessions and selected chart/interaction data in Redis
- MyBatis-Plus, XML mappers, logical deletion, and pagination
- MinIO storage for avatars, covers, audio, lyrics, MVs, chat images, and carousel images
- Native WebSocket messaging at `/ws`
- Scheduled aggregation/cleanup jobs for song, playlist, and MV play counts and carousel resources
- Sensitive-word filtering, audio metadata reading, and MV cover processing

### Current administration status

- CAPTCHA login UI, overview cards, singer list, and singer create/edit pages are present
- Song and album pages are placeholders
- The backend contains administration APIs for users, songs, singers, albums, playlists, MVs, carousels, feedback, types, and dashboard data
- The administration client is not fully aligned with the current backend: some requests use `/admin/**` while the backend exposes `/api/admin/**`; the client sends an `Authorization` header while the backend reads a `token` header; and the backend has no controller matching `/admin/auth/login`. The administration application therefore does not work end-to-end in its current state

## Technology stack

| Module | Main technologies |
| --- | --- |
| Backend | Java 17, Spring Boot 3.0.6, Spring Security, MyBatis-Plus 3.5.5, MySQL, Redis, Druid, MinIO, WebSocket, JavaCV |
| User application | Vue 3.5, TypeScript, Vite 6, Pinia, Vue Router, Vue I18n, Howler, UnoCSS, Swiper, Axios |
| Administration | Vue 3.5, TypeScript, Vite 6, Element Plus, Vue Router, Axios |

## Prerequisites

- JDK 17
- Maven 3.8 or newer
- Node.js 20 or newer
- pnpm for the user application and npm for the administration application
- MySQL 8
- Redis
- MinIO

> The repository currently contains no schema, migration, or seed SQL. Before starting the backend, you must provide a `jm_music` database schema that matches the entities and mappers. Creating an empty database alone is not sufficient.

## Local development

### 1. Configure infrastructure

Edit `backend/src/main/resources/application-dev.yml` and replace:

- `spring.datasource.url`, `username`, and `password`
- `spring.data.redis.host`, `port`, and `database`
- `minio.endpoint`, `accessKey`, and `secretKey`

`backend/src/main/resources/application.yml` activates the `dev` profile by default. The backend listens on port `8082`. The committed development configuration contains addresses and sample credentials from the original private environment; do not use them unchanged in a public or production environment.

MinIO buckets are created by the backend when each resource type is uploaded for the first time. The current implementation also gives newly created buckets a public-read policy, so review this behavior before deployment.

### 2. Start the backend

```bash
cd backend
mvn spring-boot:run
```

- Default API URL: `http://localhost:8082`
- Default WebSocket URL: `ws://localhost:8082/ws`

### 3. Start the user application

Development endpoints are defined in `frontend-user/.env.development`.

```bash
cd frontend-user
pnpm install
pnpm dev
```

The default Vite URL is normally `http://localhost:5173`.

### 4. Start the administration application

Its API base URL is currently hard-coded in `frontend-management/src/utils/request.ts` as `http://localhost:8082`. Because the API contracts described above are not yet aligned, you can inspect the UI after starting it, but full functionality requires additional integration work.

```bash
cd frontend-management
npm install
npm run dev -- --port 5174
```

Port `5174` is specified to avoid a conflict with the user application when both are running.

## Build and checks

```bash
# Backend tests and package
cd backend
mvn clean package

# User application type-check and production build
cd frontend-user
pnpm build

# Administration type-check and production build
cd frontend-management
npm run build
```

Backend tests and startup depend on configured MySQL, Redis, and MinIO services. To create the JAR before a test environment is available, use `mvn clean package -DskipTests`.

## Configuration reference

- User development environment: `frontend-user/.env.development`
- User production environment: `frontend-user/.env.production`
- Shared backend configuration: `backend/src/main/resources/application.yml`
- Backend development configuration: `backend/src/main/resources/application-dev.yml`
- Backend production configuration: `backend/src/main/resources/application-prod.yml`

The current user production environment points HTTP API/assets to `127.0.0.1:8081` while WebSocket still points to `localhost:8082`. Replace these values before a production build, and review CORS, WebSocket origins, the MinIO endpoint, and bucket access policies together.

## Known limitations

- No database initialization scripts or demo data are included
- Administration login, route prefixes, and token headers are not aligned with the backend
- Administration song and album pages are not implemented; singer deletion currently only logs to the console
- Environment-specific addresses and credentials remain in development and production configuration and should be moved to secure external configuration or environment variables
- No Docker Compose, automated deployment configuration, or license file is currently included
