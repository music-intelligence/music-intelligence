#!/usr/bin/env python3
"""Download chosen files of a Zenodo record and check them against pinned MD5
sums, the counterpart of hf_fetch.py for weights published on Zenodo. Runs on a
GPU worker (sent by ssh_worker.py) before each take; when the files are already
in place it only checks the manifest and returns at once.

    zenodo_fetch.py RECORD DIR FILE=MD5...

The manifest (DIR/.mib-manifest.json) has hf_fetch.py's shape: the record, and
each file's size, MD5 (as Zenodo lists it, checked here) and sha256.

Needs only python3 and curl. An interrupted download resumes.
"""
from __future__ import annotations

import hashlib
import json
import subprocess
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path


def digests(path: Path) -> tuple[str, str]:
    md5, sha = hashlib.md5(), hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 22), b""):
            md5.update(block)
            sha.update(block)
    return md5.hexdigest(), sha.hexdigest()


def main() -> None:
    if len(sys.argv) < 4 or any("=" not in a for a in sys.argv[3:]):
        sys.exit(__doc__)
    record, root = sys.argv[1], Path(sys.argv[2])
    want = dict(a.rsplit("=", 1) for a in sys.argv[3:])
    manifest_path = root / ".mib-manifest.json"
    if manifest_path.exists():
        m = json.loads(manifest_path.read_text())
        if m.get("record") == record and all(
                (root / f).is_file() and m["files"].get(f, {}).get("md5") == md5
                and (root / f).stat().st_size == m["files"][f]["size"] for f, md5 in want.items()):
            print(f"zenodo_fetch: record {record} already in {root}", file=sys.stderr)
            return
    root.mkdir(parents=True, exist_ok=True)

    def one(item: tuple[str, str]) -> tuple[str, dict]:
        f, md5 = item
        dest, part = root / f, root / f"{f}.part"
        if not dest.is_file():
            url = f"https://zenodo.org/api/records/{record}/files/{f}/content"
            subprocess.run(["curl", "-fsSL", "--retry", "5", "-A", "mib-worker/1.0", "-C", "-", "-o", str(part), url], check=True)
            part.replace(dest)
        got, sha = digests(dest)
        if got != md5:
            dest.unlink()  # a damaged or different file: the next run fetches it again
            raise RuntimeError(f"{f}: MD5 {got}, expected {md5}")
        return f, {"size": dest.stat().st_size, "md5": md5, "sha256": sha}

    done = threading.Event()

    def progress() -> None:
        last, t_last = 0, time.time()
        while not done.wait(5):
            have = sum((root / n).stat().st_size for f in want for n in (f, f"{f}.part") if (root / n).is_file())
            rate = (have - last) / (time.time() - t_last) / 1e6
            last, t_last = have, time.time()
            print(f"zenodo_fetch: record {record} {have / 1e9:.1f} GB, {rate:.0f} MB/s", file=sys.stderr, flush=True)

    t0 = time.time()
    threading.Thread(target=progress, daemon=True).start()
    try:
        with ThreadPoolExecutor(max_workers=3) as pool:
            got = dict(pool.map(one, want.items()))
    finally:
        done.set()
    total = sum(i["size"] for i in got.values())
    manifest = {"repo": f"https://zenodo.org/records/{record}", "record": record, "files": got, "total_bytes": total,
                "fetched_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "fetch_s": round(time.time() - t0, 1)}
    manifest_path.write_text(json.dumps(manifest, indent=2) + "\n")
    print(f"zenodo_fetch: record {record} {total / 1e9:.1f} GB in {manifest['fetch_s']}s → {root}", file=sys.stderr)


if __name__ == "__main__":
    main()
