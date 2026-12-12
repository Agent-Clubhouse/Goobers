#!/usr/bin/env python3
"""Scripted local peer for the Paper mill example. No network or credentials."""
import json
import sys

job = json.load(sys.stdin)
stage = job["Stage"]["Name"]
if stage == "outline":
    result = {"Outputs": {"title": ["A", "B"][job["Visit"] - 1]}}
elif stage == "inspect":
    result = {"Outputs": {"reviewed": job["Inputs"]["context"]["title"]}}
elif stage == "inspect/route":
    result = {"Choice": "confirm is " + job["Inputs"]["confirm"]}
else:
    sys.exit("Unknown paper stage")
print(json.dumps(dict(Status="success", **result)))
