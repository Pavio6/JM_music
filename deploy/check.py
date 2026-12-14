"""Smoke-test the running local stack with synthetic data. Never targets a remote host."""

import json
import os
import time
import uuid
from pathlib import Path
from urllib.error import HTTPError
from urllib.parse import urlparse
from urllib.request import Request, urlopen


class Site:
    def __init__(self, role, name=None):
        name = name or role
        self.url = (
            "http://127.0.0.1:" + ("8083" if role == "admin" else "8082") + "/api/v1"
        )
        self.headers = {
            "Origin": "http://localhost:5174"
            if role == "admin"
            else "http://127.0.0.1:5173",
            "Content-Type": "application/json",
        }
        prefix = "/admin" if role == "admin" else ""
        session = self.call(
            prefix + "/sessions",
            {"name": name, "password": os.environ[name.upper() + "_PASSWORD"]},
        )
        self.headers["X-CSRF-Token"] = session["csrf"]
        assert session["role"] == role

    def call(self, path, body=None, method=None, expect=None):
        data = json.dumps(body).encode() if body is not None else None
        try:
            with urlopen(
                Request(self.url + path, data, self.headers, method=method), timeout=10
            ) as res:
                if "Set-Cookie" in res.headers:
                    cookie, *attributes = res.headers["Set-Cookie"].split("; ")
                    assert {"HttpOnly", "SameSite=Lax", "Path=/api/v1"} <= set(
                        attributes
                    )
                    if path.endswith("/sessions"):
                        assert "Max-Age=28800" in attributes
                    self.headers["Cookie"] = cookie
                assert expect is None or res.status == expect, path
                return json.loads(res.read() or "null")
        except HTTPError as err:
            if err.code != expect:
                raise AssertionError((path, err.code, err.read())) from None


def upload(kind, ext, expected="ready"):
    data = (
        Path(__file__).resolve().parents[1] / ".local/sample" / ("orbit." + ext)
    ).read_bytes()
    ticket = admin.call("/uploads", {"size": len(data), "kind": kind})
    assert urlparse(ticket["url"]).netloc == "127.0.0.1:19000"
    with urlopen(Request(ticket["url"], data, method="PUT"), timeout=10) as res:
        assert res.status == 200
    path = "/uploads/" + ticket["id"]
    for _ in range(2):
        admin.call(path + "/complete", {}, expect=204)
    for _ in range(80):
        state = admin.call(path)["status"]
        if state in ("ready", "failed"):
            assert state == expected, (kind, state)
            auditor.call(path, expect=404)
            return ticket["id"]
        time.sleep(0.25)
    raise AssertionError("Worker timeout")


admin = Site("admin")
auditor = Site("admin", "auditor")
for section in [
    "Overview",
    "Tracks",
    "Feedback",
    "Listeners",
    "Comments",
    "Audit",
    "Jobs",
    "Daily%20plays",
]:
    report = auditor.call("/admin/operations?section=" + section + "&page=1")
    assert report["total"] >= len(report["rows"])
auditor.call("/admin/artists", {"name": "No write"}, expect=403)
user = Site("listener")
user.call("/admin/artists", expect=403)
name = "Orbit " + uuid.uuid4().hex[:8]
artist = admin.call("/admin/artists", {"name": "JM Ensemble " + name})
album = admin.call("/admin/albums", {"name": "Night Studies", "artistId": artist["id"]})
failed = upload("audio", "png", expected="failed")
track = {
    "name": name,
    "albumId": album["id"],
    "audio": failed,
    "cover": upload("cover", "png"),
    "lyrics": upload("lyrics", "lrc"),
}
admin.call("/admin/songs", track, expect=400)
track["audio"] = upload("audio", "wav")
song = admin.call("/admin/songs", track)["id"]
assert all(row["id"] != song for row in auditor.call("/admin/songs") or [])
path = "/songs/" + song + "/playback-grants"
for purpose in ["download", "video"]:
    user.call("/songs/" + song + "/" + purpose + "-grants", {}, expect=404)
user.call(path, {}, expect=404)
fav = "/me/favorites/song/" + song
user.call(fav, {}, "PUT", 404)
admin.call("/me/library", expect=403)
assert not user.call("/search?ids=" + song)
assert admin.call(path, {})["url"]
assert not user.call("/search?artist=" + artist["id"])
artist_path = "/me/favorites/artist/" + artist["id"]
user.call(artist_path, {}, "PUT", 404)
admin.call("/admin/songs/" + song + "/publish", {}, expect=204)
assert user.call("/search?q=" + name[-8:])[0]["id"] == song
assert [row["id"] for row in user.call("/search?ids=" + song)] == [song]
admin.call("/admin/songs/" + song + "/publish", {}, expect=409)
user.call("/songs/" + song + "/download-grants", {}, expect=404)
assert user.call("/search?artist=" + artist["id"])[0]["albumId"] == album["id"]
assert user.call("/search?album=" + album["id"])[0]["artistId"] == artist["id"]
assert not user.call("/search?field=video&artist=" + artist["id"])
user.call("/search?field=bad", expect=400)
for _ in range(2):
    user.call(artist_path, {}, "PUT", 204)
assert [a["id"] for a in user.call("/me/library")["artists"]].count(artist["id"]) == 1
assert user.call("/search?ids=" + song)[0]["artistFollowed"]
user.call(artist_path, method="DELETE", expect=204)
assert not user.call("/search?ids=" + song)[0]["artistFollowed"]
grant = user.call(path, {})
with urlopen(Request(grant["url"], headers={"Range": "bytes=0-3"})) as res:
    assert res.status == 206 and res.read() == b"RIFF"
try:
    urlopen(grant["url"].split("?")[0])
    raise AssertionError("Private object publicly accessible")
except HTTPError as err:
    assert err.code in [403, 404]
pl = uuid.uuid4().hex
endpoint = "/me/playlists/" + pl
for _ in range(2):
    user.call(fav, {}, "PUT", 204)
playlist = {"name": name, "ids": [song, song], "version": 0, "public": False}
user.call(endpoint, playlist, "PUT", 204)
user.call(endpoint, playlist, "PUT", 409)
second = Site("listener", "second")
assert (
    user.call("/search?ids=" + song)[0]["liked"]
    and not second.call("/search?ids=" + song)[0]["liked"]
)
pl_fav = "/me/favorites/playlist/" + pl
user.call(pl_fav, {}, "PUT", 204)
assert next(p for p in user.call("/me/library")["playlists"] if p["id"] == pl)["liked"]
user.call(pl_fav, method="DELETE", expect=204)
assert not next(p for p in user.call("/me/library")["playlists"] if p["id"] == pl)[
    "liked"
]
assert not any(p["id"] == pl for p in second.call("/me/library")["playlists"])
start = "/me/starts/" + uuid.uuid4().hex
for _ in range(2):
    user.call(start, dict(kind="playlist", target=pl), "PUT", 204)
second.call(start, dict(kind="playlist", target=pl), "PUT", 404)
user.call(start, dict(kind="video", target=song), "PUT", 404)
second.call(endpoint, dict(playlist, version=1), "PUT", 409)
second.call("/me/favorites/playlist/" + pl, {}, "PUT", 404)
second.call(endpoint + "?version=1", method="DELETE", expect=409)
user.call(endpoint, dict(playlist, version=1, ids=[uuid.uuid4().hex]), "PUT", 400)
assert next(p for p in user.call("/me/library")["playlists"] if p["id"] == pl)[
    "ids"
] == [song, song]
user.call(endpoint, dict(playlist, version=1, ids=[song]), "PUT", 204)
user.call(endpoint + "?version=1", method="DELETE", expect=409)
user.call(endpoint + "?version=2", method="DELETE", expect=204)
event = "/me/listens/" + uuid.uuid4().hex
report_start = time.time()
for ms in [12000, 12000, 1000]:
    user.call(event, {"song": song, "elapsedMs": ms}, "PUT", 204)
snapshot = user.call("/me/library")
assert snapshot["recent"][0] == song and snapshot["favorites"].count(song) == 1
assert snapshot["topArtists"]
# The first report can span midnight, so only require the portion inside today.
assert song not in snapshot["releases"]
if report_start % 86400 >= 12 and report_start // 86400 == time.time() // 86400:
    assert snapshot["todayMs"] >= 12000
user.call(fav, method="DELETE", expect=204)
assert not user.call("/search?ids=" + song)[0]["liked"]
old = user.call("/me/queue")
q = dict(old, ids=[song, song], current=1)
saved = user.call("/me/queue", q, "PUT")
assert user.call("/me/queue") == saved
user.call("/me/queue", q, "PUT", 409)
user.call("/me/queue", dict(old, version=saved["version"]), "PUT")
csrf = user.headers.pop("X-CSRF-Token")
user.call(path, {}, expect=403)
user.headers["X-CSRF-Token"] = csrf
admin.call("/me/community", expect=403)
user.call("/me/events", expect=426)
origin = user.headers.pop("Origin")
user.call("/me/events", expect=403)
user.headers["Origin"] = origin
comment_path = "/me/comments/" + song
user.call(comment_path, {"text": name, "parent": ""}, expect=204)
comment = second.call(comment_path)[0]
likes = "/me/likes/" + comment["id"]
for _ in range(2):
    second.call(likes, {}, "PUT", 204)
assert user.call(comment_path)[0]["likes"] == 1
second.call(comment_path, {"text": "Reply", "parent": comment["id"]}, expect=204)
assert user.call(comment_path)[0]["parent"] == name
feedback = "/me/feedback/" + uuid.uuid4().hex
user.call(feedback, {"text": name}, "PUT", 204)
second.call(feedback, method="DELETE", expect=404)
assert not any(t["text"] == name for t in second.call("/me/community")["feedback"])


def action(action, ids, text="", expect=204):
    admin.call("/admin/actions", dict(action=action, ids=ids, text=text), expect=expect)


auditor.call(
    "/admin/actions", dict(action="hide", ids=[comment["id"]], text=""), expect=403
)
user.call("/admin/operations?section=Overview&page=1", expect=403)
action("reply", [feedback.split("/")[-1]], "Thanks")
assert any(
    t["text"] == name and t["reply"] == "Thanks"
    for t in user.call("/me/community")["feedback"]
)
term = uuid.uuid4().hex
action("blockTerm", [term], name)
try:
    user.call(comment_path, dict(text=name, parent=""), expect=404)
finally:
    action("removeTerm", [term])
now = int(time.time())
placement = "/admin/placements/" + song
schedule = dict(label=name, start=now - 60, end=now + 300, priority=1)
auditor.call(placement, schedule, "PUT", 403)
admin.call(placement, dict(schedule, end=now - 120), "PUT", 400)
admin.call(placement, dict(schedule, start=now + 100), "PUT", 204)
assert not any(item["id"] == song for item in user.call("/me/placements"))
admin.call(placement, schedule, "PUT", 204)
assert any(item["id"] == song for item in user.call("/me/placements"))
for section in [
    "Placements",
    "Filters",
    "Artists",
    "Albums",
    "Daily plays",
    "Top tracks",
]:
    assert "rows" in admin.call(
        "/admin/operations?section=" + section.replace(" ", "+") + "&page=1"
    )
category = uuid.uuid4().hex
curated = uuid.uuid4().hex
curator = "/admin/collections/" + curated
action("addTag", [category], name)
assert admin.call("/admin/operations?section=Categories&page=1")["total"] > 0
pick = dict(name=name, public=True, ids=[song], version=0, category=category)
auditor.call(curator, pick, "PUT", 403)
user.call(curator, pick, "PUT", 403)
admin.call(curator, pick, "PUT", 204)
admin.call(curator, pick, "PUT", 409)
assert any(
    p["id"] == curated and p["label"] == name and not p["mine"]
    for p in user.call("/me/library")["playlists"]
)
assert any(p["id"] == curated and p["mine"] for p in admin.call("/admin/collections"))
action("removeCategory", [category], expect=409)
admin.call(curator, dict(pick, version=1, public=False), "PUT", 204)
assert not any(p["id"] == curated for p in user.call("/me/library")["playlists"])
action("hide", [comment["id"]])
assert all(x["id"] != comment["id"] for x in user.call(comment_path))
action("restore", [comment["id"]])
action("unpublish", [song, "f" * 32], expect=409)
assert user.call(path, {})["url"]
other = admin.call("/admin/albums", dict(name="Other", artistId=artist["id"]))
action("moveTrack", [song], other["id"], 409)
action("retire", [song], expect=409)
preserved = uuid.uuid4().hex
edit = "/me/playlists/" + preserved
user.call(edit, playlist, "PUT", 204)
action("unpublish", [song])
user.call(path, {}, expect=404)
projected = next(
    p for p in user.call("/me/library")["playlists"] if p["id"] == preserved
)
assert projected["version"] == 2 and not projected["ids"]
user.call(edit, dict(playlist, version=2), "PUT", 409)
renamed = dict(playlist, version=2, name=name + " edited", ids=[])
user.call(edit, renamed, "PUT", 204)
action("retire", [song])
action("publish", [song], expect=409)
action("recover", [song])
action("moveTrack", [song], other["id"])
assert not any(item["id"] == song for item in user.call("/me/placements"))
action("removePlacement", [song])
user.call(path, {}, expect=404)
assert not user.call("/search?ids=" + song)
action("publish", [song])
user.call(edit, dict(renamed, version=3), "PUT", 409)
restored = next(
    p for p in user.call("/me/library")["playlists"] if p["id"] == preserved
)
assert (
    restored["version"] == 4
    and restored["ids"] == [song, song]
    and restored["name"] == renamed["name"]
)
user.call(edit + "?version=4", method="DELETE", expect=204)
assert user.call("/search?ids=" + song)[0]["albumId"] == other["id"]
for section in ["Videos", "Category+mix", "Open+feedback", "Replied+feedback"]:
    assert "total" in admin.call("/admin/operations?section=" + section + "&page=1")
assert user.call(path, {})["url"]
assert any(
    x["title"] == "publish"
    for x in admin.call("/admin/operations?section=Audit&page=1")["rows"]
)
profiles = [c.call("/me/community")["me"] for c in [user, second]]
pair = [user, second]
try:
    for client, alias in zip(pair, ["North", "South"]):
        client.call(
            "/me/profile",
            dict(alias=alias, bio="", public=True, inbox=False),
            "PUT",
            204,
        )
    peer = profiles[1]["id"]
    action("renameListener", [peer], "Southern")
    assert second.call("/me/community")["me"]["alias"] == "Southern"
    me = profiles[0]["id"]
    send = "/me/conversations/" + peer
    receive = "/me/conversations/" + me
    msg = dict(id=uuid.uuid4().hex, text=name)
    user.call(send, msg, expect=403)
    second.call(
        "/me/profile", dict(alias="South", bio="", public=True, inbox=True), "PUT", 204
    )
    user.call("/me/follows/" + peer, {}, "PUT", 204)
    assert any(
        p["id"] == me and p["follower"] for p in second.call("/me/community")["people"]
    )
    start = second.call("/me/changes?after=0")
    after = start[-1]["revision"] if start else 0
    while len(start) == 100:
        start = second.call("/me/changes?after=" + str(after))
        if start:
            after = start[-1]["revision"]
    for _ in range(2):
        user.call(send, msg, expect=204)
    user.call(send, dict(msg, text="Different"), expect=409)
    assert sum(m["id"] == msg["id"] for m in second.call(receive)) == 1
    command = "/me/messages/" + msg["id"]
    second.call(command, method="DELETE", expect=404)
    second.call(command, {}, "PUT", 204)
    assert user.call(send)[0]["read"]
    user.call(command, method="DELETE", expect=204)
    assert second.call(receive)[0]["text"] == "" and second.call(receive)[0]["recalled"]
    changes = second.call("/me/changes?after=" + str(after))
    assert [item["kind"] for item in changes] == ["sent", "read", "recall"]
    assert [item["revision"] for item in changes] == list(range(after + 1, after + 4))
    links = "/me/profiles/" + peer + "/"
    assert user.call(links + "followers") == []
    assert any(x["id"] == me for x in second.call(links + "followers"))
    opts = dict(
        alias="South",
        bio="",
        public=True,
        inbox=True,
        showFollowers=True,
        showFollowing=False,
        showPlaylists=True,
    )
    second.call("/me/profile", opts, "PUT", 204)
    assert any(x["id"] == me for x in user.call(links + "followers"))
    shared = uuid.uuid4().hex
    resource = "/me/playlists/" + shared
    second.call(resource, playlist, "PUT", 204)
    try:
        assert not any(x["id"] == shared for x in user.call(links + "playlists"))
        second.call(resource, dict(playlist, version=1, public=True), "PUT", 204)
        assert any(x["id"] == shared for x in user.call(links + "playlists"))
        second.call("/me/profile", dict(opts, public=False, inbox=False), "PUT", 204)
        assert not user.call(links + "followers") and not user.call(links + "playlists")
        assert not second.call("/me/community")["me"]["showFollowers"]
        action("renameListener", [peer], "Southern", 409)
    finally:
        version = next(
            x["version"]
            for x in second.call("/me/library")["playlists"]
            if x["id"] == shared
        )
        second.call(resource + "?version=" + str(version), method="DELETE", expect=204)
    user.call("/me/follows/" + peer, method="DELETE", expect=204)
finally:
    for client, profile in zip(pair, profiles):
        client.call("/me/profile", profile, "PUT", 204)
action("disable", [peer])
try:
    second.call("/me", expect=401)
finally:
    action("enable", [peer])
second.call("/me", expect=401)
for client in [admin, user, auditor]:
    previous = client.headers["Cookie"]
    client.call("/me", method="DELETE", expect=204)
    client.headers["Cookie"] = previous
    client.call("/me", expect=401)
print(
    "PASS: isolated sessions, private uploads, worker, publication, search, Range, queue conflict and CSRF"
)
