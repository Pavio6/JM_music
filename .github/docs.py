"""Check relative links without making network requests from untrusted documentation."""

import re
from pathlib import Path
from urllib.parse import unquote, urlparse

for page in [*Path(".").glob("*.md"), *Path("docs").rglob("*.md")]:
    for href in re.findall(r"\]\(([^) ]+)\)", page.read_text()):
        url = urlparse(href)
        if not url.scheme and url.path and not url.netloc:
            target = (page.parent / unquote(url.path)).resolve()
            if not target.is_relative_to(Path.cwd()) or not target.exists():
                raise SystemExit(f"{page}: broken link {href}")
