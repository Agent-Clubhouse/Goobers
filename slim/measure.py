"""Reproduce the comparison size figures using the active Go target."""
import json
from pathlib import Path
import subprocess

root = Path(__file__).resolve().parent.parent


def measure(package):
    template = "{{if .Module}}{{.Module.Path}}|{{.Dir}}|{{join .GoFiles \" \"}}{{end}}"
    lines = subprocess.check_output(["go", "list", "-deps", "-f", template, package], cwd=root, text=True)
    modules = set()
    own, total = 0, 0
    for row in lines.splitlines():
        module, directory, files = row.split("|")
        if module != "github.com/goobers/goobers":
            modules.add(module)
            continue
        count = sum(len((Path(directory) / name).read_bytes().splitlines()) for name in files.split())
        total += count
        if Path(directory).is_relative_to(root / "slim"):
            own += count
    return {"entry": package, "project_go_lines": total, "slim_go_lines": own, "external_modules": len(modules)}


if __name__ == "__main__":
    for name in ("./cmd/goobers", "./cmd/goobers-cloud", "./slim/cmd"):
        print(json.dumps(measure(name)))
