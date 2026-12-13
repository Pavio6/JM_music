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
    def __init__(self, role):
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
            {"name": role, "password": os.environ[role.upper() + "_PASSWORD"]},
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
                    self.headers["Cookie"] = res.headers["Set-Cookie"].split(";")[0]
                assert expect is None or res.status == expect, path
                return json.loads(res.read() or "null")
        except HTTPError as err:
            if err.code != expect:
                raise AssertionError((path, err.code, err.read())) from None


def upload(kind, ext):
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
        if state == "ready":
            return ticket["id"]
        assert state != "failed", kind
        time.sleep(0.25)
    raise AssertionError("Worker timeout")


admin = Site("admin")
user = Site("listener")
user.call("/admin/artists", expect=403)
name = "Orbit " + uuid.uuid4().hex[:8]
artist = admin.call("/admin/artists", {"name": "JM Ensemble " + name})
album = admin.call("/admin/albums", {"name": "Night Studies", "artistId": artist["id"]})
draft = admin.call(
    "/admin/songs",
    {
        "name": name,
        "albumId": album["id"],
        "audio": upload("audio", "wav"),
        "cover": upload("cover", "png"),
        "lyrics": upload("lyrics", "lrc"),
    },
)
song = draft["id"]
path = "/songs/" + song + "/playback-grants"
user.call(path, {}, expect=404)
fav = "/me/favorites/song/" + song
user.call(fav, {}, "PUT", 404)
admin.call("/me/library", expect=403)
assert not user.call("/search?ids=" + song)
assert admin.call(path, {})["url"]
admin.call("/admin/songs/" + song + "/publish", {}, expect=204)
assert user.call("/search?q=" + name[-8:])[0]["id"] == song
assert [row["id"] for row in user.call("/search?ids=" + song)] == [song]
admin.call("/admin/songs/" + song + "/publish", {}, expect=409)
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
user.call(endpoint, dict(playlist, version=1, ids=[uuid.uuid4().hex]), "PUT", 400)
assert next(p for p in user.call("/me/library")["playlists"] if p["id"] == pl)[
    "ids"
] == [song, song]
user.call(endpoint, dict(playlist, version=1, ids=[song]), "PUT", 204)
user.call(endpoint + "?version=1", method="DELETE", expect=409)
user.call(endpoint + "?version=2", method="DELETE", expect=204)
event = "/me/listens/" + uuid.uuid4().hex
for ms in [12000, 12000, 1000]:
    user.call(event, {"song": song, "elapsedMs": ms}, "PUT", 204)
snapshot = user.call("/me/library")
assert snapshot["recent"][0] == song and snapshot["favorites"].count(song) == 1
assert snapshot["todayMs"] >= 12000 and song not in snapshot["releases"]
user.call(fav, method="DELETE", expect=204)
old = user.call("/me/queue")
q = dict(old, ids=[song, song], current=1)
saved = user.call("/me/queue", q, "PUT")
assert user.call("/me/queue") == saved
user.call("/me/queue", q, "PUT", 409)
user.call("/me/queue", dict(old, version=saved["version"]), "PUT")
csrf = user.headers.pop("X-CSRF-Token")
user.call(path, {}, expect=403)
user.headers["X-CSRF-Token"] = csrf
for client in [admin, user]:
    previous = client.headers["Cookie"]
    client.call("/me", method="DELETE", expect=204)
    client.headers["Cookie"] = previous
    client.call("/me", expect=401)
print(
    "PASS: isolated sessions, private uploads, worker, publication, search, Range, queue conflict and CSRF"
)
