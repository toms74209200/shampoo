import json
import re
import subprocess
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import issues_record, run_shampoo

scenarios("../../features/ask.feature")


def question(**fields) -> dict:
    return {
        "title": "How should pull requests be merged?",
        "background": "The task adds merging, and the docs name no method.",
        "decision": "Merge by squash.",
        "alternatives": "A merge commit.",
        "tradeoffs": "A linear history, but the commits of a task are lost.",
        "references": ["internal/merge.go:12"],
        **fields,
    }


def issues(gh_state) -> list:
    return json.loads((gh_state / "issues.json").read_text())


def ask(workspace, shampoo_binary, fake_bin, run_result, asked: dict) -> None:
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo ask", stdin=json.dumps(asked))
    run_result.update({"stdout": result.stdout, "stderr": result.stderr, "returncode": result.returncode})


@when('I run "shampoo ask" with the question')
def when_asking_question(workspace, shampoo_binary, fake_bin, run_result, datatable):
    asked = dict(datatable)
    ask(workspace, shampoo_binary, fake_bin, run_result, {**asked, "references": asked["references"].split(", ")})


@when('I run "shampoo ask" with a question')
def when_asking(workspace, shampoo_binary, fake_bin, run_result):
    ask(workspace, shampoo_binary, fake_bin, run_result, question())


@when(parsers.parse('I run "shampoo ask" with a question without its "{fields}"'))
def when_asking_without(workspace, shampoo_binary, fake_bin, run_result, fields):
    missing = fields.split(", ")
    ask(workspace, shampoo_binary, fake_bin, run_result, {name: value for name, value in question().items() if name not in missing})


@when(parsers.parse('I run "shampoo ask" with a question whose title has {count:d} characters'))
def when_asking_long_title(workspace, shampoo_binary, fake_bin, run_result, count):
    ask(workspace, shampoo_binary, fake_bin, run_result, question(title="t" * count))


@when(parsers.parse('I run "shampoo ask" with a question of {count:d} references'))
def when_asking_references(workspace, shampoo_binary, fake_bin, run_result, count):
    ask(workspace, shampoo_binary, fake_bin, run_result, question(references=["r"] * count))


@given('"shampoo ask" has asked a question')
def given_asked(workspace, shampoo_binary, fake_bin):
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo ask", stdin=json.dumps(question()))
    assert result.returncode == 0, (
        f"precondition failed: shampoo ask exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.parse("{count:d} changed files"))
def given_changed_files(workspace, count):
    for i in range(count):
        (workspace / f"changed-{i:02}.txt").write_text(f"{i}\n")


@given(parsers.parse("{count:d} changed files with paths of {length:d} characters"))
def given_long_paths(workspace, count, length):
    parent = "/".join(["d" * 200] * (length // 201))
    (workspace / parent).mkdir(parents=True)
    for i in range(count):
        (workspace / parent / f"{i:02}".ljust(length - len(parent) - 1, "f")).write_text(f"{i}\n")


@given("the default branch is checked out")
def given_default_branch(workspace, default_branch):
    subprocess.run(["git", "-C", str(workspace), "checkout", "-q", default_branch], check=True)


def named_files(gh_state) -> list:
    return re.findall(r"^ +- `(.+)`$", issues(gh_state)[0]["body"], re.MULTILINE)


@then(parsers.parse('the issue names the changed files "{paths}"'))
def then_changed_files(gh_state, paths):
    got = named_files(gh_state)
    assert got == paths.split(", "), f"got {got!r} in {issues(gh_state)[0]['body']!r}"


@then(parsers.parse("the issue names {count:d} changed files"))
def then_changed_count(gh_state, count):
    got = named_files(gh_state)
    assert len(got) == count, f"got {got!r} in {issues(gh_state)[0]['body']!r}"


@then("the issue names the latest commit")
def then_latest_commit(workspace, gh_state):
    head = subprocess.run(["git", "-C", str(workspace), "rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    body = issues(gh_state)[0]["body"]
    assert head in body, f"body={body!r}"


@then(parsers.parse('an issue without a label is open titled "{title}"'))
def then_issue(gh_state, title):
    got = [(issue["labels"], issue["state"], issue["title"]) for issue in issues(gh_state)]
    assert got == [([], "OPEN", title)], f"got issues {got!r}"


@then(parsers.parse('the issue is recorded as a question of the task "{task}"'))
def then_issue_recorded(workspace, gh_state, task):
    record = issues_record(workspace)
    lines = [json.loads(line) for line in record.read_text().splitlines()] if record.exists() else []
    want = [{"issue": issue["url"], "kind": "question", "task": task} for issue in issues(gh_state)]
    assert lines == want, f"got {lines!r}, want {want!r}"


@then(parsers.parse('the issue says "{text}"'))
def then_issue_says(gh_state, text):
    body = issues(gh_state)[0]["body"]
    assert text in body, f"body={body!r}"


@then(parsers.parse("the issue has at most {count:d} characters"))
def then_issue_length(gh_state, count):
    body = issues(gh_state)[0]["body"]
    assert 0 < len(body) <= count, f"got {len(body)} characters"


@then("no issue is open")
def then_no_issue(gh_state):
    assert issues(gh_state) == [], f"got issues {issues(gh_state)!r}"


@then(parsers.parse('the statistics have {count:d} question for task "{task}"'))
def then_statistics_questions(workspace, count, task):
    common = subprocess.run(
        ["git", "-C", str(workspace), "rev-parse", "--path-format=absolute", "--git-common-dir"],
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    stats = Path(common) / "shampoo" / "stats.jsonl"
    lines = [json.loads(line) for line in stats.read_text().splitlines()] if stats.exists() else []
    got = [line.get("questions") for line in lines if line.get("task") == task]
    assert got == [count], f"got questions {got!r} in {lines!r}"
