#!/usr/bin/env python3
"""Builds Shopfront's store from fixtures/shop/src/ through a freshly built openrecord binary, in a
temporary git repository, so every record is validated and hash-stamped exactly as `record write` does.

    python3 fixtures/shop/build.py            # every body must be written; replaces fixtures/shop/store/
    python3 fixtures/shop/build.py --check    # validate only; a TODO body gets a valid placeholder

A source is `key: value` header lines (title, description, components, initiated-by, qualifies, serves,
depends-on; lists space-separated), a `---` line, and the body. Every failing record is reported with its
findings, and every warning, before the script exits. Run it with the Go version the repository needs,
for example MISE_GO_VERSION=1.26.11. Nothing outside the temporary directory and fixtures/shop/store/ is
written: CLAUDE_CONFIG_DIR points into the temporary directory too.
"""

import json
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
from outline import ACTORS, COMPONENTS  # noqa: E402

LIST_FIELDS = ("components", "initiated-by", "qualifies", "serves", "depends-on")


def read_source(path):
    with open(path) as f:
        text = f.read()
    header_text, _, body = text.partition("\n---\n")
    header = {}
    for line in header_text.splitlines():
        if not line.strip():
            continue
        key, _, value = line.partition(":")
        value = value.strip()
        header[key.strip()] = value.split() if key.strip() in LIST_FIELDS else value
    return header, body.strip() + "\n"


def placeholder(store_path, header):
    kind = store_path.split("/")[1] if store_path.startswith("specs/") else "decision"
    if kind == "decision":
        return "## Context\n\nTODO.\n\n## Decision\n\nTODO.\n\n## Alternatives\n\nTODO.\n\n## Consequences\n\nTODO.\n"
    actors = " ".join("@actor:" + a for a in header.get("initiated-by", []))
    scenario = "### Scenario: placeholder\n\n- **GIVEN** a state\n- **WHEN** an action\n- **THEN** an outcome\n"
    if kind == "quality":
        scenario += "- **MEASURE** p95 under 1 s\n"
    parts = [f"## Purpose\n\nTODO {actors}.\n".replace(" .", "."), "## Scenarios\n\n" + scenario]
    if kind == "flow":
        parts.append("## Main flow\n\n1. TODO.\n")
    if kind == "process":
        parts += ["## Trigger\n\nTODO.\n", "## Main flow\n\n1. TODO.\n"]
    if kind == "lifecycle":
        parts.append("## States and transitions\n\n- draft → done (placeholder)\n")
    return "\n".join(parts)


def decision_order(decisions):
    """Decisions sorted so every decision comes after the decisions it depends on."""
    by_path = {path: header for path, header, _ in decisions}
    done, order = set(), []

    def visit(path, trail):
        if path in done:
            return
        if path in trail:
            raise SystemExit(f"depends-on cycle through {path}")
        for target in by_path.get(path, {}).get("depends-on", []):
            if target in by_path:
                visit(target, trail | {path})
        done.add(path)
        order.append(path)

    for path in sorted(by_path):
        visit(path, set())
    index = {path: i for i, path in enumerate(order)}
    return sorted(decisions, key=lambda d: index[d[0]])


def main():
    check_only = "--check" in sys.argv[1:]
    work = tempfile.mkdtemp(prefix="shop-build-")
    env = dict(os.environ, CLAUDE_CONFIG_DIR=os.path.join(work, "claude"))
    try:
        binary = os.path.join(work, "openrecord")
        subprocess.run(["go", "build", "-o", binary, "./cmd/openrecord"], cwd=REPO, env=env, check=True)
        project = os.path.join(work, "project")
        os.makedirs(project)
        subprocess.run(["git", "init", "-q"], cwd=project, check=True)

        def openrecord(*args):
            return subprocess.run([binary, *args], cwd=project, env=env, capture_output=True, text=True)

        def must(*args):
            result = openrecord(*args)
            if result.returncode != 0:
                raise SystemExit(f"openrecord {' '.join(args[:3])}: {result.stdout}{result.stderr}")

        for component, path, title, description in COMPONENTS:
            os.makedirs(os.path.join(project, path), exist_ok=True)
            open(os.path.join(project, path, ".keep"), "w").close()
            must("component", "add", component, "--path", path, "--title", title, "--description", description)
        for actor, kind, description in ACTORS:
            must("actor", "add", actor, "--kind", kind, "--description", description)

        sources = []
        src = os.path.join(HERE, "src")
        for root, _, files in os.walk(src):
            for name in files:
                if name.endswith(".md"):
                    full = os.path.join(root, name)
                    store_path = os.path.relpath(full, src).replace(os.sep, "/")
                    header, body = read_source(full)
                    sources.append((store_path, header, body))

        levels = sorted({os.path.dirname(p) for p, _, _ in sources})
        for level in levels:
            must("level", "add", level)

        specs = [s for s in sources if s[0].startswith("specs/")]
        functional = sorted((s for s in specs if not s[0].startswith("specs/quality/")), key=lambda s: s[0])
        quality = sorted((s for s in specs if s[0].startswith("specs/quality/")), key=lambda s: s[0])
        decisions = decision_order([s for s in sources if s[0].startswith("decisions/")])

        todo, failures, warnings = [], [], []
        for store_path, header, body in functional + quality + decisions:
            if body.strip() == "TODO":
                todo.append(store_path)
                body = placeholder(store_path, header)
            args = ["record", "write", store_path, "--title", header.get("title", ""),
                    "--description", header.get("description", ""), "--body", body]
            for field, flag in (("components", "--components"), ("initiated-by", "--initiated-by"),
                                ("qualifies", "--qualifies"), ("serves", "--serves"), ("depends-on", "--depends-on")):
                for value in header.get(field, []):
                    args += [flag, value]
            result = openrecord(*args)
            try:
                output = json.loads(result.stdout)
            except json.JSONDecodeError:
                output = {}
            if result.returncode != 0:
                findings = output.get("findings") or [{"code": "error", "message": (result.stdout + result.stderr).strip()}]
                failures.append((store_path, findings))
                continue
            for warning in output.get("warnings") or []:
                warnings.append((store_path, warning))

        for store_path, findings in failures:
            print(f"FAIL {store_path}")
            for f in findings:
                print(f"     {f.get('code')}: {f.get('message')}")
        for store_path, w in warnings:
            print(f"WARN {store_path}: {w.get('code')}: {w.get('message')}")

        validate = openrecord("validate")
        written = len(sources) - len(failures)
        print(f"{written}/{len(sources)} records written, {len(failures)} failed, {len(warnings)} warnings, "
              f"{len(todo)} still TODO; validate exit {validate.returncode}")
        if validate.returncode != 0 and not failures:
            print(validate.stdout[-3000:])

        if failures or validate.returncode != 0:
            return 1
        if check_only:
            return 0
        if todo:
            print("not replacing store/: some bodies are still TODO (use --check while writing)")
            return 1
        target = os.path.join(HERE, "store")
        shutil.rmtree(target, ignore_errors=True)
        shutil.copytree(os.path.join(project, ".openrecord"), target,
                        ignore=shutil.ignore_patterns(".env", ".gitignore", ".searches", ".qmd"))
        print(f"wrote {target}")
        return 0
    finally:
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
