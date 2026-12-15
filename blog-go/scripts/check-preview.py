#!/usr/bin/env python3
"""Smoke-test the built reader, admin and API with a disposable database."""
import json
import os
from pathlib import Path
import signal
import subprocess
import tempfile
import time
from urllib.error import HTTPError
from urllib.request import ProxyHandler, build_opener

ROOT = Path(__file__).resolve().parents[1]
LOCAL = build_opener(ProxyHandler({}))


def get(port, path):
    with LOCAL.open(f"http://127.0.0.1:{port}{path}", timeout=3) as response:
        return response.read()


def check():
    for name in ("blog", "admin"):
        if not (ROOT / ".local-frontends" / name / "dist/index.html").is_file():
            raise SystemExit("Run python3 scripts/prepare-frontends.py --build first")
    env = {k: v for k, v in os.environ.items() if not k.startswith("BLOG_")}
    with tempfile.TemporaryDirectory() as data:
        env["BLOG_DATA_DIR"] = data
        process = subprocess.Popen(["bash", "scripts/preview.sh"], cwd=ROOT, env=env)
        try:
            deadline = time.monotonic() + 180
            while time.monotonic() < deadline:
                if process.poll() is not None:
                    raise RuntimeError(f"Preview exited early ({process.returncode})")
                try:
                    if (Path(data) / "initial-admin.txt").is_file() and json.loads(get(8888, "/healthz")).get("status") == "ok":
                        break
                except OSError:
                    pass
                time.sleep(0.2)
            else:
                raise TimeoutError("Preview did not start")
            for name, port, route in (("blog", 8080, "/articles/1"), ("admin", 8081, "/login")):
                index = (ROOT / ".local-frontends" / name / "dist/index.html").read_bytes()
                if not index or get(port, "/") != index or get(port, route) != index:
                    raise RuntimeError(f"{name} returned the wrong application")
                if json.loads(get(port, "/api/healthz")).get("status") != "ok":
                    raise RuntimeError(f"{name} API unavailable")
                try:
                    get(port, "/missing.js")
                except HTTPError as exc:
                    if exc.code != 404:
                        raise
                else:
                    raise RuntimeError(f"{name} hid a missing asset")
            if process.poll() is not None:
                raise RuntimeError("Preview exited during checks")
        finally:
            if process.poll() is None:
                process.send_signal(signal.SIGINT)
                try:
                    process.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()
                    raise
        if process.returncode:
            raise RuntimeError(f"Preview shutdown failed ({process.returncode})")
    print("Reader, admin, API, SPA fallback, missing assets and graceful shutdown passed.")


if __name__ == "__main__":
    check()
