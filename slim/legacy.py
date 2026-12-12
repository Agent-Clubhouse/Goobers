"""Offline compatibility driver for the retained Goobers executable."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

here = Path(__file__).resolve().parent
binary = here.parent / "bin/goobers"
probe = (here / "examples/probe.yaml").read_text()
target = "config/gaggles/demo/workflows/probe.yaml"


def command(root, *args, code=0):
    env = {"HOME": str(root.parent), "PATH": os.environ["PATH"], "GIT_CONFIG_NOSYSTEM": "1"}
    result = subprocess.run([binary, *args, root], capture_output=True, env=env,
                            text=True, timeout=60)
    assert result.returncode == code, (args, result.returncode, result.stderr[:160])
    return result.stdout


def init(root, source=probe):
    command(root, "init", "--demo")
    if source:
        (root / target).write_text(source)


def validate(root):
    report = json.loads(command(root, "validate", "--json"))
    assert report["ok"] and report["counts"]["errors"] == 0


def history(root, phase):
    runs = json.loads(command(root, "runs", "list", "--json"))["runs"]
    assert len(runs) == 1 and runs[0]["phase"] == phase, [r["phase"] for r in runs]
    key = runs[0]["runId"]
    path = root / "gaggles/demo/runs" / key
    events = [json.loads(line) for line in (path / "events.jsonl").read_text().splitlines()]
    assert sum(e["type"] == "run.finished" for e in events) == 1
    return key, events


def stages(events):
    return [e["stage"] for e in events if e["type"] == "stage.started"]


def check_probe(root):
    validate(root)
    dot = command(root, "workflow", "show", "--dot", "probe")
    for edge in ('"inspect" -> "check"', '"check" -> "record" [label="pass"]',
                 '"check" -> "@abort" [label="fail"]', '"record" -> "<complete>"'):
        assert edge in dot
    for _ in range(2):
        command(root, "run", "--request-id", "a17", "demo/probe")
    key, events = history(root, "completed")
    assert stages(events) == ["inspect", "record"]
    assert [e["verdict"] for e in events if e["type"] == "gate.evaluated"] == ["pass"]
    return key


def terminals(root):
    for name, before, after, phase, code in [
        ("abort", "equals: success", "equals: failure", "aborted", 1),
        ("escalate", 'pass: record, fail: "@abort"', 'pass: "@escalate", fail: record', "escalated", 3)
    ]:
        copy = root.parent / name
        init(copy, probe.replace(before, after))
        command(copy, "run", "demo/probe", code=code)
        assert stages(history(copy, phase)[1]) == ["inspect"]


def results(root):
    reserved = '{"n":2,"errorCode":"ISSUE_OVER_SCOPE","errorMessage":"split item","errorRetryable":false}'
    for i, (data, exit_code, version, phase, code, reason) in enumerate([
        ('{"n":2}', 0, "", "completed", 0, ""),
        ('{"noWork":true}', 0, "", "completed", 0, "no-work"),
        (None, 0, "", "aborted", 1, "missing_result_file"),
        ('{}', 0, "2.0", "completed", 0, ""),
        ('{}', 0, "3.1", "aborted", 1, "missing_expected_outputs"),
        (reserved, 0, "", "completed", 0, ""),
        (reserved, 7, "", "escalated", 3, "ISSUE_OVER_SCOPE"),
        (reserved.replace("false", "true"), 7, "", "aborted", 1, "ISSUE_OVER_SCOPE"),
        ('{"n":2}', 7, "", "aborted", 1, "nonzero_exit"),
    ]):
        copy = root.parent / str(i)
        script = root.parent / "fixture"
        write = f"""printf '%s' '{data}' > "$GOOBERS_INPUT_RESULTFILE" """ if data else ""
        script.write_text(f"#!/bin/sh\n{write}\nexit {exit_code}\n")
        script.chmod(0o700)
        text = probe.replace("[git, --version]", f'["{script}"]', 1)
        additional = '      expectedOutputs: ["n"]\n' if version else ''
        text = text.replace("      next:", "      inputs: {resultFile: answer.json}\n" + additional + "      next:")
        if version == "3.1":
            text = text.replace("2.0", "3.1").replace("metadata: {name: probe}",
                'metadata: {name: probe, annotations: {goobers.dev/allow-preview-features: "true"}}')
        init(copy, text)
        command(copy, "run", "demo/probe", code=code)
        events = history(copy, phase)[1]
        stage = next(e for e in events if e["type"] == "stage.finished")
        outputs = stage.get("outputs", {})
        assert not set(outputs).intersection({"errorCode", "errorRetryable", "errorMessage"})
        if data and '"n"' in data:
            assert outputs["n"] == 2
        assert ("record" in stages(events)) == (not reason)
        assert reason in json.dumps(events), (i, reason)
        print("G06", i, phase, reason, file=sys.stderr, flush=True)


def portable(case, root):
    if case == "P01":
        text = probe.split("      next:")[0].replace("inspect", "hello")
        init(root, text)
        validate(root)
        assert '"hello" -> "<complete>"' in command(root, "workflow", "show", "--dot", "probe")
        command(root, "run", "demo/probe")
        assert stages(history(root, "completed")[1]) == ["hello"]
    elif case == "P02":
        for n, expected in [(2, "report"), (1, "skip")]:
            copy = root.parent / str(n)
            script = root.parent / "count"
            script.write_text(f"""#!/bin/sh
printf '%s' '{json.dumps({"count": n})}' > "$GOOBERS_INPUT_RESULTFILE"
""")
            script.chmod(0o700)
            text = probe.replace("inspect", "read").replace("record", "report").replace("check", "gate")
            text = text.replace("[git, --version]", f'["{script}"]', 1)
            text = text.replace("      next:", "      inputs: {resultFile: answer.json}\n      next:")
            text = text.replace("  gates:", """    - name: skip
      type: deterministic
      goal: Skip the report.
      run: {command: [git, --version], workspace: scratch}
  gates:""")
            text = text.replace("gate: status-equals, params: {equals: success}",
                                'check: output-numeric-gte, params: {key: count, threshold: "2"}')
            init(copy, text.replace('fail: "@abort"', "fail: skip"))
            validate(copy)
            command(copy, "run", "demo/probe")
            events = history(copy, "completed")[1]
            assert stages(events) == ["read", expected]
            assert [e["target"] for e in events if e["type"] == "gate.evaluated"] == [expected]
    elif case == "P03":
        for i, bad in enumerate([
                probe.replace("name: record", "name: inspect"),
                probe.replace(', fail: "@abort"', ""),
                probe.replace("pass: record", "pass: missing"),
                probe.replace("type: deterministic", "type: agentic\n      goober: missing", 1),
                probe.replace("next: check", "next: inspect")]):
            copy = root.parent / str(i)
            init(copy, bad)
            report = json.loads(command(copy, "validate", "--json", code=1))
            assert not report["ok"] and report["counts"]["errors"] > 0
    else:
        raise ValueError("no legacy probe")


def legacy(case, root):
    if case.startswith("P"):
        portable(case, root)
    elif case == "G01":
        init(root, None)
        validate(root)
        command(root, "run", "demo")
        key, events = history(root, "completed")
        trace = json.loads(command(root, "trace", "--json", key))
        assert trace["identity"]["runId"] == key and "completed" in json.dumps(trace)
        assert stages(events) == ["curate", "implement", "review", "merge-preview"]
        assert [(e["gate"], e["verdict"]) for e in events if e["type"] == "gate.evaluated"] == [("review-verdict", "pass")]
        assert any(b'"mock"' in f.read_bytes() and b'"merge-preview"' in f.read_bytes()
                   for f in (root / "gaggles/demo/runs" / key / "artifacts").rglob("*") if f.is_file())
    elif case == "G02":
        init(root)
        key = check_probe(root)
        command(root, "run", "--request-id", "a17", "demo/demo", code=1)
        assert history(root, "completed")[0] == key
    elif case == "G03":
        terminals(root)
    elif case == "G04":
        for before, after, reason in [('dslVersion: "2.0"', '', "DVL001"),
                                      ('2.0', '3.1', "DVL011"), ('pass: record', 'pass: unknown', "WF004"),
                                      (', fail: "@abort"', '', "WF007")]:
            copy = root.parent / reason
            init(copy, probe.replace(before, after))
            data = json.loads(command(copy, "validate", "--json", code=1))
            assert not data["ok"] and data["counts"]["errors"] > 0
            assert any(e["file"].endswith("probe.yaml") and e["code"] == reason for e in data["findings"])
    elif case == "G05":
        init(root)
        data = command(root, "validate", "--target", "cloud", "--format", "json", code=1)
        assert not json.loads(data)["cloudReady"] and "RUNTIME002" in data and "RUNTIME003" in data
    elif case == "G06":
        results(root)
    elif case == "G08":
        shutil.copytree(here / "testdata/g08", root)
        validate(root)
        check_probe(root)


if __name__ == "__main__":
    for case in sys.argv[1:] or ["G01", "G02", "G03", "G04", "G05", "G06", "G08"]:
        with tempfile.TemporaryDirectory() as tmp:
            try:
                legacy(case, Path(tmp) / "root")
                print(case, "PASS", flush=True)
            except (AssertionError, KeyError, subprocess.TimeoutExpired) as err:
                print(case, "FAIL", repr(err), flush=True)
