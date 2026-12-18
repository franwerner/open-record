#!/usr/bin/env python3
"""Builds a fixture project: a directory laid out like any project that uses openrecord, whose store is
written only through openrecord's own commands. Fixtures live in evals/fixtures/<name>/; see evals/fixtures/README.md.

    evals/harness/fixture.py list
    evals/harness/fixture.py build <name> --into <dir> [--openrecord <binary>]
    evals/harness/fixture.py check <name> [--openrecord <binary>]
    evals/harness/fixture.py import <.openrecord dir> --name <name>

`build` creates <dir> (which must not exist, or be empty), runs `git init`, copies the fixture's `files/`
tree into it as is (file modes kept), creates every component's directory, and writes the store with `component add`, `actor add`, `level add` and `record write`, then
`check add` for every check project.json lists, then runs `validate`. A record whose body is still TODO refuses the build. `check` builds into a temporary
directory that is removed afterwards, giving each TODO body a valid placeholder, so a fixture can be
validated while it is being written.

Without --openrecord, the binary is built from this checkout into a temporary directory (run it with the
Go version the repository needs, e.g. MISE_GO_VERSION=1.26.11). CLAUDE_CONFIG_DIR is pointed at a
temporary directory for every command, so nothing is written to the user's Claude Code configuration.
"""

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
# EVALS_FIXTURES points at another folder of fixtures, for the harness's own tests.
FIXTURES = os.environ.get("EVALS_FIXTURES") or os.path.join(REPO, "evals", "fixtures")
LIST_FIELDS = ("components", "initiated-by", "qualifies", "serves", "depends-on")
FLAGS = (("components", "--components"), ("initiated-by", "--initiated-by"), ("qualifies", "--qualifies"),
         ("serves", "--serves"), ("depends-on", "--depends-on"))


def fixture_names():
    return sorted(name for name in os.listdir(FIXTURES)
                  if os.path.isfile(os.path.join(FIXTURES, name, "project.json")))


def read_source(path):
    """A source is `key: value` header lines, a `---` line, and the record's body."""
    with open(path) as f:
        text = f.read()
    header_text, separator, body = text.partition("\n---\n")
    if not separator:
        raise SystemExit(f"{path}: no `---` line between the header and the body")
    header = {}
    for line in header_text.splitlines():
        if line.strip():
            key, _, value = line.partition(":")
            key, value = key.strip(), value.strip()
            header[key] = value.split() if key in LIST_FIELDS else value
    return header, body.strip() + "\n"


def read_fixture(name):
    root = os.path.join(FIXTURES, name)
    if not os.path.isfile(os.path.join(root, "project.json")):
        raise SystemExit(f"no fixture {name!r}; the fixtures are: {', '.join(fixture_names())}")
    with open(os.path.join(root, "project.json")) as f:
        project = json.load(f)
    records_dir = os.path.join(root, "records")
    sources = []
    for directory, _, files in os.walk(records_dir):
        for file in sorted(files):
            if file.endswith(".md"):
                full = os.path.join(directory, file)
                store_path = os.path.relpath(full, records_dir).replace(os.sep, "/")
                header, body = read_source(full)
                sources.append((store_path, header, body))
    return project, sorted(sources)


def spec_type(store_path):
    return store_path.split("/")[1] if store_path.startswith("specs/") else None


def placeholder(store_path, header):
    kind = spec_type(store_path)
    if kind is None:
        return "## Context\n\nTODO.\n\n## Decision\n\nTODO.\n\n## Alternatives\n\nTODO.\n\n## Consequences\n\nTODO.\n"
    actors = "".join(" @actor:" + actor for actor in header.get("initiated-by", []))
    scenario = "### Scenario: placeholder\n\n- **GIVEN** a state\n- **WHEN** an action\n- **THEN** an outcome\n"
    if kind == "quality":
        scenario += "- **MEASURE** p95 under 1 s\n"
    parts = [f"## Purpose\n\nTODO{actors}.\n", "## Scenarios\n\n" + scenario]
    if kind == "flow":
        parts.append("## Main flow\n\n1. TODO.\n")
    if kind == "process":
        parts += ["## Trigger\n\nTODO.\n", "## Main flow\n\n1. TODO.\n"]
    if kind == "lifecycle":
        parts.append("## States and transitions\n\n- draft → done (placeholder)\n")
    return "\n".join(parts)


def write_order(sources):
    """Functional specs, then quality specs (they qualify functional ones), then decisions (they serve
    specs), each decision after the decisions it depends on."""
    functional = [s for s in sources if spec_type(s[0]) not in (None, "quality")]
    quality = [s for s in sources if spec_type(s[0]) == "quality"]
    decisions = {s[0]: s for s in sources if spec_type(s[0]) is None}
    ordered, done = [], set()

    def visit(path, trail):
        if path in done:
            return
        if path in trail:
            raise SystemExit(f"depends-on cycle through {path}")
        for target in decisions[path][1].get("depends-on", []):
            if target in decisions:
                visit(target, trail | {path})
        done.add(path)
        ordered.append(decisions[path])

    for path in sorted(decisions):
        visit(path, set())
    return functional + quality + ordered


LEVELS = ("ambiguous", "medium", "concrete")
STOPWORDS = set("""a an the and or but if of to in on at by for from with without into onto over under as is are was
were be been being it its this that these those there their them they we our you your he she his her not no
nor so than then too very can could should would will shall may might must do does did done has have had
having what which who whom whose when where why how all any each every some such only own same other more
most less few both either neither one two three first last new old also just again still yet ever
about after before during while until because since though although whether out up down off once here
get gets got make makes made via per against between within across through""".split())


def words(text):
    return re.findall(r"[a-z0-9]+", text.lower())


def stem(word):
    for suffix in ("ing", "ed", "es", "s"):
        if len(word) > len(suffix) + 3 and word.endswith(suffix):
            return word[: -len(suffix)]
    return word


def content_stems(text):
    return {stem(w) for w in words(text) if len(w) > 2 and w not in STOPWORDS}


def copied_phrase(prompt, record_text):
    """The first run of three words in the prompt, two of them content words, that the record also
    contains, or None."""
    record = " " + " ".join(words(record_text)) + " "
    tokens = words(prompt)
    for i in range(len(tokens) - 2):
        run = tokens[i:i + 3]
        if sum(1 for w in run if len(w) > 2 and w not in STOPWORDS) >= 2 and " " + " ".join(run) + " " in record:
            return " ".join(run)
    return None


def check_queries(name, project, sources):
    """Every problem with evals/fixtures/<name>/queries/: files that do not parse, targets or `also` records
    that do not exist, missing levels, and prompts that use the target's vocabulary."""
    root = os.path.join(FIXTURES, name, "queries")
    if not os.path.isdir(root):
        return 0, []
    by_path = {path: (header, body) for path, header, body in sources}
    components = {c["id"] for c in project["components"]}
    files, problems = 0, []
    for directory, _, names in os.walk(root):
        for file in sorted(names):
            if not file.endswith(".json"):
                continue
            files += 1
            full = os.path.join(directory, file)
            where = os.path.relpath(full, os.path.join(FIXTURES, name))
            try:
                with open(full) as f:
                    entry = json.load(f)
            except (OSError, json.JSONDecodeError) as err:
                problems.append((where, f"does not parse: {err}"))
                continue
            target = entry.get("target", "")
            expected = os.path.relpath(full, root).replace(os.sep, "/")[: -len(".json")] + ".md"
            if target != expected:
                problems.append((where, f"target {target!r} is not {expected!r}, the record this file is named after"))
            if target not in by_path:
                problems.append((where, f"target {target!r} is not a record of the fixture"))
                continue
            for other in entry.get("also", []):
                if other == target or other not in by_path:
                    problems.append((where, f"also {other!r} is the target or not a record of the fixture"))
            queries = entry.get("queries", [])
            if not queries:
                continue
            levels = [q.get("level") for q in queries]
            for level in LEVELS:
                if level not in levels:
                    problems.append((where, f"no {level} query"))
            header, body = by_path[target]
            title = content_stems(header.get("title", ""))
            record_text = "\n".join([header.get("title", ""), header.get("description", ""), body])
            for query in queries:
                level, prompt = query.get("level"), query.get("prompt", "").strip()
                label = f"{level} query"
                if level not in LEVELS:
                    problems.append((where, f"level {level!r} is not one of {', '.join(LEVELS)}"))
                if not prompt:
                    problems.append((where, f"{label} has no prompt"))
                    continue
                shared = sorted(title & content_stems(prompt))
                if shared:
                    problems.append((where, f"{label} shares the title's words: {', '.join(shared)}"))
                phrase = copied_phrase(prompt, record_text)
                if phrase:
                    problems.append((where, f"{label} copies {phrase!r} from the record"))
                if level in ("ambiguous", "medium"):
                    named = sorted(components & set(words(prompt)))
                    if named:
                        problems.append((where, f"{label} names the component: {', '.join(named)}"))
    return files, problems


def check_tasks(name, project, sources):
    """Every problem with evals/fixtures/<name>/tasks/: files that do not parse, code files outside every
    component, governing or `also` records that do not exist, and a situation or task that copies a
    governing record's wording."""
    root = os.path.join(FIXTURES, name, "tasks")
    if not os.path.isdir(root):
        return 0, []
    by_path = {path: (header, body) for path, header, body in sources}
    paths = []
    for component in project["components"]:
        for path in [component["path"]] if component.get("path") else component.get("paths", []):
            paths.append(path.rstrip("/") + "/")
    files, problems = 0, []
    for file in sorted(os.listdir(root)):
        if not file.endswith(".json"):
            continue
        files += 1
        where = os.path.join("tasks", file)
        try:
            with open(os.path.join(root, file)) as f:
                entry = json.load(f)
        except (OSError, json.JSONDecodeError) as err:
            problems.append((where, f"does not parse: {err}"))
            continue
        code = entry.get("files", [])
        if not code:
            problems.append((where, "no files"))
        for path in code:
            if not any(prefix == "./" or path.startswith(prefix) for prefix in paths):
                problems.append((where, f"file {path!r} is under no component's path"))
        governs, also = entry.get("governs", []), entry.get("also", [])
        if not governs:
            problems.append((where, "no governs"))
        for record in governs + also:
            if record not in by_path:
                problems.append((where, f"{record!r} is not a record of the fixture"))
        for record in sorted(set(governs) & set(also)):
            problems.append((where, f"{record!r} is in both governs and also"))
        for field in ("situation", "task"):
            text = entry.get(field, "").strip()
            if not text:
                problems.append((where, f"no {field}"))
                continue
            for record in governs:
                if record not in by_path:
                    continue
                header, body = by_path[record]
                phrase = copied_phrase(text, "\n".join([header.get("title", ""), header.get("description", ""), body]))
                if phrase:
                    problems.append((where, f"{field} copies {phrase!r} from {record}"))
    return files, problems


def openrecord_binary(given, work, env):
    if given:
        return os.path.abspath(given)
    binary = os.path.join(work, "openrecord")
    subprocess.run(["go", "build", "-o", binary, "./cmd/openrecord"], cwd=REPO, env=env, check=True)
    return binary


def build(name, into, binary, allow_todo):
    project, sources = read_fixture(name)
    if os.path.exists(into) and os.listdir(into):
        raise SystemExit(f"{into} is not empty; give a new or empty directory")
    work = tempfile.mkdtemp(prefix="fixture-")
    env = dict(os.environ, CLAUDE_CONFIG_DIR=os.path.join(work, "claude"))
    try:
        binary = openrecord_binary(binary, work, env)
        os.makedirs(into, exist_ok=True)
        subprocess.run(["git", "init", "-q"], cwd=into, check=True)
        files = os.path.join(FIXTURES, name, "files")
        if os.path.isdir(files):
            # copytree copies with copy2, which keeps each file's mode (an executable script stays one).
            shutil.copytree(files, into, dirs_exist_ok=True)

        def openrecord(*args):
            return subprocess.run([binary, *args], cwd=into, env=env, capture_output=True, text=True)

        def must(*args):
            result = openrecord(*args)
            if result.returncode != 0:
                raise SystemExit(f"openrecord {' '.join(args[:3])} failed:\n{result.stdout}{result.stderr}")

        for component in project["components"]:
            paths = component.get("paths") or [component["path"]]
            args = ["component", "add", component["id"]]
            for path in paths:
                directory = os.path.join(into, path)
                os.makedirs(directory, exist_ok=True)
                open(os.path.join(directory, ".keep"), "w").close()
                args += ["--path", path]
            must(*args, "--title", component["title"], "--description", component["description"])
        for actor in project.get("actors", []):
            args = ["actor", "add", actor["id"], "--kind", actor["kind"], "--description", actor["description"]]
            for alias in actor.get("aliases", []):
                args += ["--alias", alias]
            must(*args)
        # A level the project names keeps its own title and description; any other takes the defaults.
        named = {level["coordinate"]: level for level in project.get("levels", [])}
        levels = set(named)
        for path, _, _ in sources:
            level = os.path.dirname(path)
            # Every ancestor too, below the store roots and the components `component add` created.
            while level.count("/") >= (2 if level.startswith("decisions/") else 1):
                levels.add(level)
                level = os.path.dirname(level)
        for level in sorted(levels, key=lambda level: (level.count("/"), level)):
            if level in named:
                must("level", "add", level, "--title", named[level]["title"], "--description", named[level]["description"])
            else:
                must("level", "add", level)

        todo, failures, warnings = [], [], []
        for store_path, header, body in write_order(sources):
            if body.strip() == "TODO":
                todo.append(store_path)
                if not allow_todo:
                    continue
                body = placeholder(store_path, header)
            args = ["record", "write", store_path, "--title", header.get("title", ""),
                    "--description", header.get("description", ""), "--body", body]
            if header.get("status"):
                args += ["--status", header["status"]]
            for field, flag in FLAGS:
                for value in header.get(field, []):
                    args += [flag, value]
            result = openrecord(*args)
            try:
                output = json.loads(result.stdout)
            except json.JSONDecodeError:
                output = {}
            if result.returncode != 0:
                failures.append((store_path, output.get("findings")
                                 or [{"code": "error", "message": (result.stdout + result.stderr).strip()}]))
                continue
            warnings += [(store_path, w) for w in output.get("warnings") or []]

        # Checks name the decisions that justify them, so they are declared once every record is written.
        for check in project.get("checks", []):
            args = ["check", "add", check["id"], "--command", check["command"], "--justified-by", check["justified-by"]]
            for flag in ("enforces", "config"):
                for value in check.get(flag, []):
                    args += ["--" + flag, value]
            if check.get("needs"):
                args += ["--needs", check["needs"]]
            result = openrecord(*args)
            if result.returncode != 0:
                failures.append((f"checks.json: {check['id']}", [{"code": "error", "message": (result.stdout + result.stderr).strip()}]))

        for store_path, findings in failures:
            print(f"FAIL {store_path}")
            for f in findings:
                print(f"     {f.get('code')}: {f.get('message')}")
        for store_path, w in warnings:
            print(f"WARN {store_path}: {w.get('code')}: {w.get('message')}")
        if todo and not allow_todo:
            print(f"TODO {len(todo)} records have no body yet, e.g. {todo[0]}; use `check` while writing")

        validate = openrecord("validate")
        skipped = 0 if allow_todo else len(todo)
        record_failures = sum(1 for path, _ in failures if not path.startswith("checks.json"))
        checks = len(project.get("checks", []))
        print(f"{name}: {len(sources) - record_failures - skipped}/{len(sources)} records written, "
              f"{checks - (len(failures) - record_failures)}/{checks} checks declared, {len(failures)} failed, "
              f"{len(warnings)} warnings, {len(todo)} TODO; validate exit {validate.returncode}")
        if validate.returncode != 0 and not failures:
            print(validate.stdout[-3000:])
        return 1 if failures or validate.returncode != 0 or (todo and not allow_todo) else 0
    finally:
        shutil.rmtree(work, ignore_errors=True)



def frontmatter(path):
    """A store file's frontmatter as a dict (scalars as strings, [a, b] lists as lists) and its body."""
    with open(path) as f:
        text = f.read().replace("\r\n", "\n")
    if not text.startswith("---\n"):
        raise SystemExit(f"{path}: no frontmatter")
    block, _, body = text[4:].partition("\n---\n")
    fields = {}
    for line in block.splitlines():
        key, _, value = line.partition(":")
        value = value.strip()
        if value.startswith("[") and value.endswith("]"):
            fields[key.strip()] = [item.strip() for item in value[1:-1].split(",") if item.strip()]
        else:
            if len(value) >= 2 and value[0] == value[-1] == '"':
                value = json.loads(value)
            fields[key.strip()] = value
    return fields, body.lstrip("\n")


def import_store(store, name):
    """Turn an existing .openrecord/ store into evals/fixtures/<name>/: project.json (components, actors, and
    every level's title and description) and one source per record, so `build` writes the same records
    back through openrecord's own commands."""
    root = os.path.join(FIXTURES, name)
    if os.path.exists(os.path.join(root, "records")):
        raise SystemExit(f"{root}/records already exists; choose another name or remove it first")
    with open(os.path.join(store, "components.json")) as f:
        components = json.load(f)["components"]
    actors = []
    if os.path.exists(os.path.join(store, "actors.json")):
        with open(os.path.join(store, "actors.json")) as f:
            actors = json.load(f)["actors"]
    project = {"name": name, "components": [], "actors": [], "levels": []}
    for component in components:
        fields, _ = frontmatter(os.path.join(store, "decisions", component["id"], "INDEX.md"))
        project["components"].append({"id": component["id"], "paths": component["paths"],
                                      "title": fields["title"], "description": fields["description"]})
    for actor in actors:
        entry = {"id": actor["id"], "kind": actor["kind"], "description": actor["description"]}
        if actor.get("aliases"):
            entry["aliases"] = actor["aliases"]
        project["actors"].append(entry)
    count = 0
    for kind in ("decisions", "specs"):
        for directory, _, files in sorted(os.walk(os.path.join(store, kind))):
            for file in sorted(files):
                full = os.path.join(directory, file)
                relative = os.path.relpath(full, store).replace(os.sep, "/")
                fields, body = frontmatter(full)
                if file == "INDEX.md":
                    level = os.path.dirname(relative)
                    if level.count("/") >= (2 if kind == "decisions" else 1):
                        project["levels"].append({"coordinate": level, "title": fields["title"],
                                                  "description": fields["description"]})
                    continue
                if not file.endswith(".md"):
                    continue
                header = [f"title: {fields['title']}", f"description: {fields['description']}"]
                if fields.get("status", "accepted") != "accepted":
                    header.append(f"status: {fields['status']}")
                for key in LIST_FIELDS:
                    if fields.get(key):
                        values = fields[key] if isinstance(fields[key], list) else [fields[key]]
                        header.append(f"{key}: {' '.join(values)}")
                target = os.path.join(root, "records", relative)
                os.makedirs(os.path.dirname(target), exist_ok=True)
                with open(target, "w") as f:
                    f.write("\n".join(header) + "\n---\n" + body)
                count += 1
    with open(os.path.join(root, "project.json"), "w") as f:
        json.dump(project, f, indent=2, ensure_ascii=False)
        f.write("\n")
    print(f"{name}: {count} records, {len(project['components'])} components, {len(project['actors'])} actors, "
          f"{len(project['levels'])} levels written to {root}")
    return 0


def main():
    parser = argparse.ArgumentParser(description="Build a fixture project through openrecord's own commands.")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("list", help="list the fixtures")
    build_parser = commands.add_parser("build", help="build a fixture into a new or empty directory")
    build_parser.add_argument("name")
    build_parser.add_argument("--into", required=True, help="the project directory to create")
    build_parser.add_argument("--openrecord", help="an openrecord binary; built from this checkout when absent")
    import_parser = commands.add_parser("import", help="turn an existing .openrecord/ store into a new fixture's sources")
    import_parser.add_argument("store", help="the .openrecord/ directory to import")
    import_parser.add_argument("--name", required=True, help="the new fixture's name, evals/fixtures/<name>/")
    check_parser = commands.add_parser("check", help="validate a fixture in a temporary directory")
    check_parser.add_argument("name")
    check_parser.add_argument("--openrecord", help="an openrecord binary; built from this checkout when absent")
    args = parser.parse_args()

    if args.command == "list":
        for name in fixture_names():
            project, sources = read_fixture(name)
            print(f"{name}\t{project.get('name', name)}\t{len(sources)} records")
        return 0
    if args.command == "import":
        return import_store(os.path.abspath(args.store), args.name)
    if args.command == "build":
        return build(args.name, os.path.abspath(args.into), args.openrecord, allow_todo=False)
    scratch = tempfile.mkdtemp(prefix="fixture-check-")
    try:
        status = build(args.name, os.path.join(scratch, "project"), args.openrecord, allow_todo=True)
    finally:
        shutil.rmtree(scratch, ignore_errors=True)
    project, sources = read_fixture(args.name)
    files, problems = check_queries(args.name, project, sources)
    for where, problem in problems:
        print(f"QUERY {where}: {problem}")
    if files:
        print(f"{args.name}: {files} query files, {len(problems)} problems")
    task_files, task_problems = check_tasks(args.name, project, sources)
    for where, problem in task_problems:
        print(f"TASK {where}: {problem}")
    if task_files:
        print(f"{args.name}: {task_files} task files, {len(task_problems)} problems")
    return 1 if status or problems or task_problems else 0


if __name__ == "__main__":
    sys.exit(main())
