-- name: Artists :many
SELECT id, name FROM artists ORDER BY name;
-- name: Albums :many
SELECT id, name FROM albums WHERE artist_id=? ORDER BY name;
-- name: AddArtist :exec
INSERT INTO artists (id,name) VALUES (?,?);
-- name: AddAlbum :exec
INSERT INTO albums (id,artist_id,name) VALUES (?,?,?);
-- name: Songs :many
SELECT s.id,s.name,s.status,a.id AS artist_id,b.id AS album_id,a.name AS artist,b.name AS album,c.object_key AS cover, t.duration_ms,s.video_id,s.video_visible,s.downloadable,
 sf.target_id AS liked_song,af.target_id AS followed_artist
FROM songs s JOIN albums b ON b.id=s.album_id JOIN artists a ON a.id=b.artist_id
JOIN assets c ON c.id=s.cover_id JOIN assets t ON t.id=s.audio_id
LEFT JOIN favorites sf ON sf.user_id=sqlc.arg(viewer) AND sf.kind='song' AND sf.target_id=s.id
LEFT JOIN favorites af ON af.user_id=sqlc.arg(viewer) AND af.kind='artist' AND af.target_id=a.id
WHERE (s.status='published' OR s.owner_id=sqlc.arg(studio_owner))
  AND (sqlc.arg(any_artist)=1 OR a.id=sqlc.arg(artist_id))
  AND (sqlc.arg(any_album)=1 OR b.id=sqlc.arg(album_id))
  AND (sqlc.arg(any_media)=1 OR (s.video_id IS NOT NULL AND s.video_visible))
  AND (LOCATE(sqlc.arg(term),CASE sqlc.arg(category) WHEN 'track' THEN s.name WHEN 'artist' THEN a.name WHEN 'album' THEN b.name ELSE concat_ws(' ',s.name,a.name,b.name) END) > 0 OR sqlc.arg(empty_search)=1)
  AND (sqlc.arg(full_catalog)=1 OR s.id IN (sqlc.slice('song_ids')))
ORDER BY s.created_at DESC,s.id LIMIT 100;
-- name: Source :one
SELECT a.object_key,COALESCE(l.object_key,'') AS lyrics FROM songs s
JOIN assets a ON a.id=s.audio_id LEFT JOIN assets l ON l.id=s.lyrics_id
WHERE s.id=? AND (s.status='published' OR s.owner_id=?);
