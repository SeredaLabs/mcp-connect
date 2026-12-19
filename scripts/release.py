"""Publish the six native build pairs from one successful main workflow."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess

REPO = "SeredaLabs/mcp-connect"
API = f"repos/{REPO}"
SUMS = "SHA256SUMS.txt"
SUFFIXES = {
    "darwin": ("-installer.pkg", "-portable.zip"),
    "linux": (".deb", "-portable.tar.gz"),
    "windows": ("-setup.exe", "-portable.zip"),
}
PACKAGES = {
    f"mcp-connect-{platform}-{arch}": suffixes
    for platform, suffixes in SUFFIXES.items()
    for arch in ("amd64", "arm64")
}


def gh(*args):
    return subprocess.check_output(["gh", *args], text=True).strip()


def api(path):
    return json.loads(gh("api", path))


def version(tag):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag):
        raise ValueError(f"Unexpected release tag {tag}")
    return tuple(map(int, tag[1:].split(".")))


def prepare(root):
    if {p.name for p in root.iterdir()} != set(PACKAGES):
        raise ValueError("Expected exactly six native artifacts")
    files = {}
    for prefix, suffixes in PACKAGES.items():
        folder = root / prefix
        if folder.is_symlink() or {p.name for p in folder.iterdir()} != {prefix+s for s in suffixes}:
            raise ValueError(f"Unexpected package set for {prefix}")
        for path in folder.iterdir():
            if path.is_symlink() or not path.is_file() or not path.stat().st_size:
                raise ValueError(f"Invalid package {path}")
            files[path.name] = path
    sums = root / SUMS
    with sums.open("x") as output:
        for name in sorted(files):
            output.write(f"{digest(files[name])}  {name}\n")
    files[SUMS] = sums
    return files


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def check_assets(assets, files):
    actual = {a["name"]: a["digest"] for a in assets if a["state"] == "uploaded"}
    expected = {name: "sha256:" + digest(path) for name, path in files.items()}
    if len(assets) != len(expected) or actual != expected:
        raise ValueError("GitHub assets do not match the local packages and checksums")


def publish(tag, sha, root):
    current = version(tag)
    if not os.getenv("GH_TOKEN") or api("user")["login"] != "SeredaLabs":
        raise RuntimeError("Configure SEREDALABS_RELEASE_TOKEN for SeredaLabs in release")
    releases = api(f"{API}/releases?per_page=100")
    published = [r["tag_name"] for r in releases if not r["draft"]]
    if tag in published:
        print(f"{tag} already published, leaving it unchanged")
        return
    if any(version(t) >= current for t in published):
        raise ValueError("Version must be newer than published releases")
    if api(f"{API}/git/ref/heads/main")["object"]["sha"] != sha:
        raise ValueError("Stale build, a newer commit is on main")
    refs = api(f"{API}/git/matching-refs/tags/{tag}")
    if any(r["ref"] == f"refs/tags/{tag}" and r["object"]["sha"] != sha for r in refs):
        raise ValueError("Existing tag points to a different commit")

    files = prepare(root)
    drafts = [r for r in releases if r["tag_name"] == tag]
    marker = f"<!-- automated-preview {sha} -->"
    title = f"MCP Connect {tag[1:]} Preview"
    if not drafts:
        gh("release", "create", tag, "-R", REPO, "--target", sha, "--draft",
           "--prerelease", "--title", title, "--generate-notes",
           "--notes", f"{marker}\nPreview installers are unsigned or ad-hoc signed. Windows ARM64 GUI support is experimental.")
    elif (len(drafts) != 1 or drafts[0]["target_commitish"] != sha
          or marker not in (drafts[0]["body"] or "")
          or drafts[0]["author"]["login"] != "SeredaLabs"):
        raise ValueError("Conflicting draft, review it before retrying")

    # A failed upload may leave a partial draft. Never replace published assets.
    info = json.loads(gh("release", "view", tag, "-R", REPO, "--json",
                         "databaseId,isDraft,targetCommitish,author"))
    if not info["isDraft"] or info["author"]["login"] != "SeredaLabs" or info["targetCommitish"] != sha:
        raise ValueError("Unexpected release metadata")
    gh("release", "upload", tag, "-R", REPO, "--clobber", *map(str, files.values()))
    release = api(f"{API}/releases/{info['databaseId']}")
    check_assets(release["assets"], files)
    if not release["draft"] or api(f"{API}/git/ref/heads/main")["object"]["sha"] != sha:
        raise ValueError("Release or main changed during upload")
    gh("release", "edit", tag, "-R", REPO, "--draft=false", "--prerelease")
    print(f"Published {tag} from {sha}", flush=True)


if __name__ == "__main__":
    publish(os.environ["TAG"], os.environ["GITHUB_SHA"], Path(os.environ["PACKAGES"]))
