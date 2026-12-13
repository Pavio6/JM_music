# Legacy inventory at e57d125

Static annotation inventory, not evidence of runtime behavior. Exclude TestController from migration.

Listener routes: `/`, `/playList`, `/leaderboard`, `/favorite`, `/user`, `/playlist/:id`, `/album/:id`, `/singer/:id`, `/song/:id`, `/search`, `/message/:id?`, `/feedback`, `/follow/:type`, `/follow/:type/:userId`, `/user/:id`, `/playlist/my/:id`

Admin route segments: `/`, `/login`, `/home`, `overview`, `songs`, `singers`, `singers/add`, `singers/edit/:id`, `albums`

Jobs: CarouselCleanupScheduler, PlaylistScheduler, SongMvScheduler, SongScheduler

Realtime: `/ws` (chat, session presence, recalls, acknowledgements, heartbeat).

| Source | Method | Path |
|---|---|---|
| TestController | GET | `/test-password` |
| AdminAlbumInfoController | GET | `/api/admin/album/list` |
| AdminAlbumInfoController | GET | `/api/admin/album/{albumId}` |
| AdminAlbumInfoController | GET | `/api/admin/album/songs/{albumId}` |
| AdminAlbumInfoController | GET | `/api/admin/album/options` |
| AdminAlbumInfoController | PUT | `/api/admin/album/{albumId}` |
| AdminAlbumInfoController | POST | `/api/admin/album` |
| AdminAlbumInfoController | DELETE | `/api/admin/album/{albumId}` |
| AdminCarouselInfoController | POST | `/api/admin/carousel/add` |
| AdminCarouselInfoController | GET | `/api/admin/carousel/optional` |
| AdminDashboardController | GET | `/api/admin/dashboard/dashboardSummary` |
| AdminDashboardController | GET | `/api/admin/dashboard/songTypeDistribution` |
| AdminDashboardController | GET | `/api/admin/dashboard/hotSongRanking` |
| AdminFeedbackController | GET | `/api/admin/feedback/list` |
| AdminFeedbackController | GET | `/api/admin/feedback/statistics` |
| AdminFeedbackController | GET | `/api/admin/feedback/{feedbackId}` |
| AdminFeedbackController | POST | `/api/admin/feedback/reply/{feedbackId}` |
| AdminPlaylistController | GET | `/api/admin/playlist/list` |
| AdminPlaylistController | POST | `/api/admin/playlist` |
| AdminPlaylistController | PUT | `/api/admin/playlist/{playlistId}` |
| AdminPlaylistController | GET | `/api/admin/playlist/{playlistId}` |
| AdminPlaylistController | DELETE | `/api/admin/playlist/{playlistId}` |
| AdminSingerInfoController | GET | `/api/admin/singer/list` |
| AdminSingerInfoController | PUT | `/api/admin/singer/{singerId}` |
| AdminSingerInfoController | GET | `/api/admin/singer/{singerId}` |
| AdminSingerInfoController | GET | `/api/admin/singer/options` |
| AdminSingerInfoController | POST | `/api/admin/singer` |
| AdminSingerInfoController | DELETE | `/api/admin/singer/{singerId}` |
| AdminSongInfoController | GET | `/api/admin/song/list` |
| AdminSongInfoController | PUT | `/api/admin/song/{songId}` |
| AdminSongInfoController | GET | `/api/admin/song/{songId}` |
| AdminSongInfoController | POST | `/api/admin/song` |
| AdminSongInfoController | DELETE | `/api/admin/song/{songId}` |
| AdminSongMvController | GET | `/api/admin/mv/list` |
| AdminSongMvController | PUT | `/api/admin/mv/{mvId}` |
| AdminSongMvController | DELETE | `/api/admin/mv/{mvId}` |
| AdminTypeInfoController | GET | `/api/admin/type/get` |
| AdminTypeInfoController | POST | `/api/admin/type/addOrUpdate` |
| AdminUserController | GET | `/api/admin/user/list` |
| AdminUserController | GET | `/api/admin/user/{userId}` |
| AdminUserController | PUT | `/api/admin/user/status` |
| AdminUserController | PUT | `/api/admin/user/{userId}` |
| CaptchaController | GET | `/common/captcha/get` |
| FileController | DELETE | `/common/file/delete` |
| FileController | POST | `/common/file/upload/image` |
| FileController | POST | `/common/file/upload/song` |
| TagsInfoController | GET | `/common/tags/list` |
| UserAlbumInfoController | GET | `/api/user/album/type` |
| UserAlbumInfoController | GET | `/api/user/album/list` |
| UserAlbumInfoController | GET | `/api/user/album/{albumId}/detail` |
| UserCarouselInfoController | GET | `/api/user/carousel/list` |
| UserCommentInfoController | POST | `/api/user/comment` |
| UserCommentInfoController | GET | `/api/user/comment` |
| UserCommentInfoController | PUT | `/api/user/comment/like/{commentId}/{isLike}` |
| UserController | POST | `/api/user/register` |
| UserController | POST | `/api/user/login` |
| UserController | POST | `/api/user/logout` |
| UserController | PUT | `/api/user/edit` |
| UserController | GET | `/api/user/{userId}/info` |
| UserController | GET | `/api/user/mine` |
| UserController | PUT | `/api/user/password` |
| UserController | GET | `/api/user/list` |
| UserController | GET | `/api/user/mine/follow/list` |
| UserController | GET | `/api/user/mine/fan/list` |
| UserFavoriteController | POST | `/api/user/favorite/{targetId}/{isFavorite}` |
| UserFavoriteController | GET | `/api/user/favorite/{userId}/list` |
| UserFavoriteController | GET | `/api/user/favorite/mine` |
| UserFeedbackController | POST | `/api/user/feedback/add` |
| UserFeedbackController | PUT | `/api/user/feedback/edit/{feedbackId}` |
| UserFeedbackController | GET | `/api/user/feedback/list` |
| UserFeedbackController | GET | `/api/user/feedback/{feedbackId}` |
| UserFeedbackController | DELETE | `/api/user/feedback/delete/{feedbackId}` |
| UserFollowController | POST | `/api/user/follow/{followedId}/{isFollow}` |
| UserFollowController | GET | `/api/user/follow/stats` |
| UserFollowController | GET | `/api/user/follow/singer/stats` |
| UserFollowController | GET | `/api/user/follow/list/{userId}` |
| UserFollowController | GET | `/api/user/follow/fan/list/{userId}` |
| UserListeningRecordController | POST | `/api/user/listening/record` |
| UserListeningRecordController | GET | `/api/user/listening/daily-duration` |
| UserListeningRecordController | GET | `/api/user/listening/most-listened-singers` |
| UserListeningRecordController | GET | `/api/user/listening/song-ranking` |
| UserPlayQueueController | POST | `/api/user/play/queue/add/{songId}` |
| UserPlayQueueController | DELETE | `/api/user/play/queue/batchDelete` |
| UserPlayQueueController | DELETE | `/api/user/play/queue/clearAll` |
| UserPlayQueueController | PUT | `/api/user/play/queue/change/play-mode` |
| UserPlayQueueController | GET | `/api/user/play/queue/current` |
| UserPlayQueueController | POST | `/api/user/play/queue/switch` |
| UserPlayQueueController | PUT | `/api/user/play/queue/{songId}/update` |
| UserPlaylistController | POST | `/api/user/playlist/create` |
| UserPlaylistController | PUT | `/api/user/playlist/{playlistId}/edit` |
| UserPlaylistController | PUT | `/api/user/playlist/{playlistId}/addSongs` |
| UserPlaylistController | DELETE | `/api/user/playlist/{playlistId}/removeSongs` |
| UserPlaylistController | GET | `/api/user/playlist/page` |
| UserPlaylistController | GET | `/api/user/playlist/{playlistId}` |
| UserPlaylistController | POST | `/api/user/playlist/{playlistId}/play` |
| UserPlaylistController | GET | `/api/user/playlist/{userId}/create` |
| UserPlaylistController | GET | `/api/user/playlist/mine` |
| UserPlaylistController | GET | `/api/user/playlist/{userId}/collect` |
| UserPlaylistController | DELETE | `/api/user/playlist/delete/{playlistId}` |
| UserPrivacyController | PUT | `/api/user/privacy/update` |
| UserRegionController | GET | `/api/user/region/list` |
| UserSearchController | GET | `/api/user/search` |
| UserSingerController | GET | `/api/user/singer/page` |
| UserSingerController | GET | `/api/user/singer/searchBySingerId` |
| UserSingerController | GET | `/api/user/singer/{singerId}` |
| UserSongController | GET | `/api/user/song/{songId}/audio-and-lyrics` |
| UserSongController | GET | `/api/user/song/download/{songId}` |
| UserSongController | GET | `/api/user/song/new` |
| UserSongController | GET | `/api/user/song/hot` |
| UserSongController | GET | `/api/user/song/rising` |
| UserSongController | POST | `/api/user/song/{targetId}/playCount` |
| UserSongController | GET | `/api/user/song/{songId}/detail` |
| UserSongController | GET | `/api/user/song/list` |
| UserSongMvController | GET | `/api/user/mv/detail/{mvId}` |
| UserSongMvController | GET | `/api/user/mv/page` |
| PrivateMessageController | GET | `/api/user/private-messages/history` |
| PrivateMessageController | GET | `/api/user/private-messages/users` |
| PrivateMessageController | DELETE | `/api/user/private-messages/{receiverId}` |
