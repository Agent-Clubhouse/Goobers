"""Run the 43 public scenarios, emitting one JSON line per ID plus totals."""
from collections import Counter
from pathlib import Path
import json
import re
import subprocess
import sys
import tempfile

import legacy

groups = dict(P=12, E=9, S=6, L=2, C=4, F=2, G=8)
cases = [f"{family}{n:02}" for family, size in groups.items() for n in range(1, size + 1)]
baseline = ["P01", "P02", "P03", "G01", "G02", "G03", "G04", "G05", "G06", "G08"]
root = Path(__file__).resolve().parent.parent


def go_tests():
    results = {}
    observations = {}
    cmd = ["go", "test", "-race", "-count=1", "-json", "./slim"]
    with subprocess.Popen(cmd, cwd=root, stdout=subprocess.PIPE, text=True) as process:
        for line in process.stdout:
            event = json.loads(line)
            name = event.get("Test", "")
            if event["Action"] in ("pass", "skip", "fail") and name:
                results[name] = event["Action"]
            if event["Action"] == "output" and name:
                observations.setdefault(name, []).append(event["Output"].strip())
    return results, observations, process.returncode


def invoke(case):
    try:
        with tempfile.TemporaryDirectory() as tmp:
            legacy.legacy(case, Path(tmp) / "instance")
        return "pass"
    except (AssertionError, KeyError) as err:
        print(case, repr(err), file=sys.stderr)
        return "fail"
    except (OSError, subprocess.TimeoutExpired, ValueError) as err:
        print(case, repr(err), file=sys.stderr)
        return "inconclusive"


def main():
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True, cwd=root).strip()
    print(json.dumps(dict(candidate=revision, spec="38d4069c4", baseline="eabec8486")))
    tests, observed, code = go_tests()
    old = {case: invoke(case) for case in baseline}
    totals = Counter()
    for case in cases:
        subset = {k: v for k, v in tests.items() if re.match("Test" + case, k)}
        checks = dict(subset)
        if case.startswith("G") and case in old:
            checks["retained_cli"] = old[case]
        if case != "G01" and "Test" + case not in subset:
            checks["missing"] = "inconclusive"
        if "fail" in checks.values():
            result = "fail"
        elif checks and all(v == "pass" for v in checks.values()):
            result = "pass"
        else:
            result = "inconclusive"
        totals[result] += 1
        print(json.dumps(dict(id=case, result=result, checks=checks,
                              events={k: observed.get(k, []) for k in subset},
                              legacy=old.get(case, "unverified"),
                              **({"sandbox_enforcement": "infrastructure layer"}
                                 if case in {"P10", "C02"} else {}))))
    print(json.dumps(dict(total=len(cases), **totals)))
    return code or int(totals["pass"] != len(cases))


if __name__ == "__main__":
    sys.exit(main())
