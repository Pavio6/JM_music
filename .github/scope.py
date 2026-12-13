"""Route PR jobs by the union of old and new paths; missing history means full CI."""

import os
import subprocess


def scope(paths):
    server = contracts = False
    sites = set()
    for path in paths or [""]:
        if path.startswith("docs/") or ("/" not in path and path.endswith(".md")):
            continue
        if path.startswith("server/"):
            server = True
            contracts |= (
                path.endswith((".sql", "sqlc.yaml", ".gen.go")) or "/store/" in path
            )
        elif path.startswith("web/apps/listener/"):
            sites.add("listener")
        elif path.startswith("web/apps/admin/"):
            sites.add("admin")
        elif path.startswith("web/"):
            sites.update(["listener", "admin"])
            contracts |= path.endswith("schema.ts")
        else:
            return True, "all", True, True
    return (
        server,
        ("all" if len(sites) > 1 else next(iter(sites), "none")),
        contracts,
        server or bool(sites),
    )


assert scope(["README.md"]) == (False, "none", False, False)
assert scope(["web/apps/admin/main.tsx"])[1] == "admin"
assert scope(["web/packages/ui/index.tsx"])[1] == "all"
assert scope(["server/go.mod", "contracts/openapi.yaml"]) == (True, "all", True, True)
paths = []
if os.getenv("BASE") and os.getenv("HEAD"):
    result = subprocess.run(
        [
            "git",
            "diff",
            "--name-only",
            "--no-renames",
            "-z",
            os.environ["BASE"] + "..." + os.environ["HEAD"],
        ],
        stdout=subprocess.PIPE,
        check=False,
    )
    if result.returncode == 0:
        paths = result.stdout.decode(errors="replace").rstrip("\0").split("\0")
# While the legacy tree is still checked out, only repository-level checks apply.
server, web, contracts, integration = scope(paths)
if os.path.isfile("backend/pom.xml") and not os.path.exists("server"):
    server, web, contracts, integration = False, "none", False, False
for key, value in zip(
    ["server", "web", "contracts", "integration"], (server, web, contracts, integration)
):
    print(f"{key}={str(value).lower()}")
