#!/usr/bin/env python3
"""Print every T3 project as JSON: title, id, and the icon T3's sidebar shows.

icon is {"kind": "image", "path": <absolute path>}, the project's chosen icon
({"kind": "lucide" | "monogram" | "emoji", ...}), or null, which means T3 draws
a monogram from the title. Mirrors ProjectFavicon.tsx and ProjectFaviconResolver.ts.
"""
import json
import os
import sqlite3

DB = os.path.expanduser("~/.t3/userdata/statev2.sqlite")
CANDIDATES = [
    "favicon.svg", "favicon.ico", "favicon.png",
    "public/favicon.svg", "public/favicon.ico", "public/favicon.png",
    "app/favicon.ico", "app/favicon.png", "app/icon.svg", "app/icon.png", "app/icon.ico",
    "src/favicon.ico", "src/favicon.svg", "src/app/favicon.ico", "src/app/icon.svg", "src/app/icon.png",
    "assets/icon.svg", "assets/icon.png", "assets/logo.svg", "assets/logo.png",
    ".idea/icon.svg",
]


def image(root, favicon_path):
    t3_json = os.path.join(root, "t3.json")
    icon_path = None
    if os.path.isfile(t3_json):
        with open(t3_json) as f:
            icon_path = json.load(f).get("iconPath")
    for rel in [favicon_path, icon_path, *CANDIDATES]:
        if rel and os.path.isfile(os.path.join(root, rel)):
            return {"kind": "image", "path": os.path.join(root, rel)}
    return None


db = sqlite3.connect(f"file:{DB}?mode=ro", uri=True)
rows = db.execute(
    "select project_id, title, workspace_root, favicon_path, project_icon_json"
    " from projection_projects where deleted_at is null order by title"
)
print(json.dumps([
    {"title": title, "id": pid,
     "icon": json.loads(icon_json) if icon_json else image(root, favicon_path)}
    for pid, title, root, favicon_path, icon_json in rows
], indent=1))
