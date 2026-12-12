"""Run from the repository root after go build -o bin/slim ./slim/cmd."""
import datetime
import time
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import urllib.request

binary = "bin/slim"
probe = Path("slim/examples/probe.yaml")
tokens = {name: secrets.token_hex(24) for name in ("east", "west", "operator")}
peers = [{"Name": n, "Token": t, "Operator": n == "operator"} for n, t in tokens.items()]


def start(source, store):
    proc = subprocess.Popen([binary, "serve", source, store, "K"],
                            env=dict(os.environ, SLIM_PEERS=json.dumps(peers)),
                            stdout=subprocess.PIPE, text=True)
    url = proc.stdout.readline().strip()
    assert url.startswith("http://127.0.0.1:"), "controller did not start"
    return proc, url


def post(url, peer, path, **body):
    req = urllib.request.Request(url + "/" + path, data=json.dumps(body).encode(),
                                 headers={"Authorization": "Bearer " + tokens[peer]})
    with urllib.request.urlopen(req, timeout=5) as response:
        return json.load(response)


def stop(proc):
    proc.kill()
    proc.wait(timeout=5)


def demo():
    with tempfile.TemporaryDirectory() as root:
        store = Path(root) / "store"
        proc, url = start(probe, store)
        try:
            receipt = post(url, "operator", "submit", Key="K", Payload="demo/probe")
            subprocess.run([binary, "worker", url], check=True, timeout=10,
                           env=dict(os.environ, SLIM_TOKEN=tokens["east"]))
        finally:
            stop(proc)
        proc, url = start(probe, store)
        try:
            assert receipt == post(url, "operator", "submit", Key="K", Payload="demo/probe")
            subprocess.run([binary, "worker", url], check=True, timeout=10,
                           env=dict(os.environ, SLIM_TOKEN=tokens["west"]))
        finally:
            stop(proc)
        run = json.loads(subprocess.check_output([binary, "status", store, "K"]))
        assert run["ID"] == receipt and run["Phase"] == "completed"
        assert [e["Detail"].strip() for e in run["Events"] if e["Kind"] == "dispatch"] == ["east", "west"]
        assert sum(e["Kind"] == "terminal" for e in run["Events"]) == 1
        print(receipt, "east → controller killed → west → completed once")


def worker_loss():
    with tempfile.TemporaryDirectory() as root:
        source = Path(root) / "probe.yaml"
        source.write_text(probe.read_text().replace("      next: check", "      timeoutSeconds: 3\n      next: check"))
        store = Path(root) / "store"
        proc, url = start(source, store)
        try:
            # A test worker accepts the job and disappears before replying.
            lost = post(url, "east", "pull")
            post(url, "east", "confirm", Key="K", Token=lost["Token"])
            deadline = datetime.datetime.fromisoformat(lost["Deadline"])
        finally:
            stop(proc)
        proc, url = start(source, store)
        try:
            time.sleep(max(0, deadline.timestamp() - time.time()))
            assert post(url, "west", "pull") is None  # Record expiry.
            for _ in range(2):
                subprocess.run([binary, "worker", url], check=True, timeout=10,
                               env=dict(os.environ, SLIM_TOKEN=tokens["west"]))
            try:
                post(url, "east", "complete", Key="K", Token=lost["Token"], Result={"Status": "success"})
            except urllib.error.HTTPError as err:
                assert err.code == 409
            else:
                raise AssertionError("stale worker accepted")
        finally:
            stop(proc)
        run = json.loads(subprocess.check_output([binary, "status", store, "K"]))
        assert [e["Attempt"] for e in run["Events"] if e["Kind"] == "dispatch"] == [1, 2, 1]
        assert run["Phase"] == "completed"
        print(run["ID"], "lost worker → verified expiry → replay-safe retry → stale result refused")


if __name__ == "__main__":
    demo()
    worker_loss()
