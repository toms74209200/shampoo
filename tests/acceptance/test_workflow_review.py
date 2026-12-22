import json
import shlex
import subprocess
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then

from conftest import issues_record, new_id, next_action, open_issue, record, run_shampoo, write_check, write_settings

scenarios("../../features/workflow-review.feature")


def stats_path(workspace: Path) -> Path:
    common = subprocess.run(
        ["git", "-C", str(workspace), "rev-parse", "--path-format=absolute", "--git-common-dir"],
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    return Path(common) / "shampoo" / "stats.jsonl"


def merged_tasks(workspace: Path) -> list:
    return [line for line in map(json.loads, stats_path(workspace).read_text().splitlines()) if "review" not in line]


def recorded_reviews(workspace: Path, kind: str) -> list:
    return [line for line in map(json.loads, stats_path(workspace).read_text().splitlines()) if line.get("review") == kind]


def add_merged_tasks(workspace: Path, count: int, questions: int, repairs: int) -> None:
    stats = stats_path(workspace)
    stats.parent.mkdir(parents=True, exist_ok=True)
    with stats.open("a") as file:
        for _ in range(count):
            summary = {"task": new_id(), "attempts": {}, "violations": {}, "findings": {}, "millis": {}, "repairs": repairs, "questions": questions}
            file.write(json.dumps(summary) + "\n")


def add_costed_task(workspace: Path, task: str, changed: int, tokens: int) -> None:
    stats = stats_path(workspace)
    stats.parent.mkdir(parents=True, exist_ok=True)
    kinds = {"input": tokens // 10, "cache-creation": tokens // 10, "cache-read": tokens - 3 * (tokens // 10), "output": tokens // 10}
    summary = {"task": task, "attempts": {}, "violations": {}, "findings": {}, "millis": {}, "repairs": 0, "questions": 0, "tokens": kinds, "changed": changed}
    with stats.open("a") as file:
        file.write(json.dumps(summary) + "\n")


def add_recorded_task(workspace: Path, task: str, **recorded) -> None:
    summary = {"task": task, "attempts": {}, "violations": {}, "findings": {}, "millis": {}, "repairs": 0, "questions": 0, **recorded}
    with stats_path(workspace).open("a") as file:
        file.write(json.dumps(summary) + "\n")


def issues(gh_state) -> list:
    return json.loads((gh_state / "issues.json").read_text())


@given(parsers.re(r"(?P<count>\d+) merged tasks? that asked a human"))
def given_tasks_asking(workspace, count):
    add_merged_tasks(workspace, int(count), questions=1, repairs=0)


@given(parsers.re(r"(?P<count>\d+) merged tasks? that entered harness repair"))
def given_tasks_repairing(workspace, count):
    add_merged_tasks(workspace, int(count), questions=0, repairs=1)


@given(parsers.re(r"(?P<count>\d+) merged tasks? that did not"))
def given_tasks_plain(workspace, count):
    add_merged_tasks(workspace, int(count), questions=0, repairs=0)


@given(parsers.parse("settings reviewing the workflow over {tasks:d} tasks with at most {questions:d} questions and {repairs:d} repairs"))
def given_review_settings(workspace, settings_sections, tasks, questions, repairs):
    settings_sections.setdefault("state-machine.workflow-review", {}).update({"tasks": tasks, "max-questions": questions, "max-repairs": repairs})
    write_settings(workspace, settings_sections)


@given(parsers.parse("settings allowing {count:d} failed workflow reviews"))
def given_review_attempts(workspace, settings_sections, count):
    settings_sections.setdefault("state-machine.workflow-review", {})["max-failed-attempts"] = count
    write_settings(workspace, settings_sections)


@given('"shampoo next" has said to review the workflow')
def given_reviewed(workspace, shampoo_binary, fake_bin):
    add_merged_tasks(workspace, 11, questions=1, repairs=0)
    next_reviews(workspace, shampoo_binary, fake_bin)


@given(parsers.re(r"(?P<count>\d+) merged tasks that asked (?P<asked>a human|nobody) and took (?P<minutes>\d+) minutes to merge"))
def given_timed_tasks(workspace, count, asked, minutes):
    stats_path(workspace).parent.mkdir(parents=True, exist_ok=True)
    for _ in range(int(count)):
        add_recorded_task(workspace, new_id(), questions=int(asked == "a human"), **{"lead-time": int(minutes)})


@given(parsers.parse('"shampoo next" has said to review the workflow for the costly task "{task}"'))
def given_reviewed_costly(workspace, shampoo_binary, fake_bin, task):
    add_costed_task(workspace, task, changed=1, tokens=1000)
    next_reviews(workspace, shampoo_binary, fake_bin)


@given(parsers.parse('"shampoo next" has said to review the workflow for {count:d} tasks that repaired the harness'))
def given_reviewed_repairs(workspace, shampoo_binary, fake_bin, count):
    add_merged_tasks(workspace, count, questions=0, repairs=1)
    next_reviews(workspace, shampoo_binary, fake_bin)


@given("a workflow review recorded without what it was raised for")
def given_unexplained_review(workspace):
    with stats_path(workspace).open("a") as file:
        file.write(json.dumps({"review": "workflow"}) + "\n")


def next_reviews(workspace, shampoo_binary, fake_bin) -> None:
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo next")
    assert result.returncode == 0 and json.loads(result.stdout)["action"] == "review-workflow", (
        f"precondition failed: shampoo next exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given('"shampoo next" has handed the workflow to a human')
def given_handed(workspace, shampoo_binary, fake_bin):
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo next")
    assert result.returncode == 0 and json.loads(result.stdout)["action"] == "wait-for-human", (
        f"precondition failed: shampoo next exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


def handing(workspace) -> list:
    record = issues_record(workspace)
    lines = [json.loads(line) for line in record.read_text().splitlines()] if record.exists() else []
    return [line["issue"] for line in lines if line["kind"] == "workflow"]


@given("an issue handing the workflow to a human is open")
def given_open_issue(workspace, gh_state):
    open_issue(workspace, gh_state, "workflow", recorded=True)


@given("the issue handing the workflow to a human is closed")
def given_closed_issue(workspace, gh_state):
    urls = handing(workspace)
    closed = [{**issue, "state": "CLOSED"} if issue["url"] in urls else issue for issue in issues(gh_state)]
    (gh_state / "issues.json").write_text(json.dumps(closed))


@then("an issue handing the workflow to a human is open")
def then_issue_open(workspace, gh_state):
    urls = handing(workspace)
    got = [issue for issue in issues(gh_state) if issue["url"] in urls and issue["state"] == "OPEN"]
    assert len(got) == 1, f"got issues {issues(gh_state)!r}, recorded {urls!r}"


def handing_body(workspace, gh_state) -> str:
    urls = handing(workspace)
    got = [issue["body"] for issue in issues(gh_state) if issue["url"] in urls]
    assert len(got) == 1, f"got issues {issues(gh_state)!r}, recorded {urls!r}"
    return got[0]


@then(parsers.parse('the issue handing the workflow to a human says "{text}"'))
def then_handing_says(workspace, gh_state, text):
    body = handing_body(workspace, gh_state)
    assert text in body, f"body={body!r}"


@then(parsers.parse("the issue handing the workflow to a human has at most {count:d} characters"))
def then_handing_length(workspace, gh_state, count):
    body = handing_body(workspace, gh_state)
    assert 0 < len(body) <= count, f"got {len(body)} characters"


@then(parsers.parse('the issue handing the workflow to a human names the issues of the questions of "{task}"'))
def then_handing_questions(workspace, gh_state, task):
    body = handing_body(workspace, gh_state)
    lines = [json.loads(line) for line in issues_record(workspace).read_text().splitlines()]
    urls = [line["issue"] for line in lines if line["task"] == task and line["kind"] == "question"]
    assert urls and all(url in body for url in urls), f"want {urls!r}, body={body!r}"


@then(parsers.parse("the next action names {count:d} question"))
def then_one_question(run_result, count):
    got = next_action(run_result).get("questions", [])
    assert len(got) == count, f"got questions {got!r}"


@then(parsers.parse("the next action names {count:d} tasks that asked a human"))
def then_asked(run_result, count):
    got = next_action(run_result).get("asked", [])
    assert len(got) == count, f"got asked {got!r}"


@then(parsers.parse("the next action names {count:d} tasks that repaired the harness"))
def then_repaired(run_result, count):
    got = next_action(run_result).get("repaired", [])
    assert len(got) == count, f"got repaired {got!r}"


@given(parsers.parse('a merged task "{task}" using {tokens:d} tokens for {changed:d} changed lines'))
def given_costed_task(workspace, task, tokens, changed):
    add_costed_task(workspace, task, changed, tokens)


@given(parsers.parse('a merged task "{task}" that asked {count:d} questions'))
def given_asking_task(workspace, gh_state, task, count):
    for _ in range(count):
        open_issue(workspace, gh_state, "question", recorded=True, state="CLOSED", task=task)
    add_recorded_task(workspace, task, questions=count)


@given(parsers.parse('a merged task "{task}" without its tokens'))
def given_unmeasured_task(workspace, task):
    add_recorded_task(workspace, task)


@given(parsers.parse('a merged task "{task}" with {repairs:d} repairs, {violations:d} violations of "{rule}" and {findings:d} findings of "{policy}"'))
def given_repairing_task(workspace, task, repairs, violations, rule, findings, policy):
    add_recorded_task(workspace, task, repairs=repairs, violations={rule: violations}, findings={policy: findings})


@given(parsers.parse("{count:d} merged tasks with {repairs:d} repairs and violations of {rules:d} rules each"))
def given_tasks_violating(workspace, count, repairs, rules):
    for _ in range(count):
        add_recorded_task(workspace, new_id(), repairs=repairs, violations={f"{new_id()}-{i}".ljust(50, "x"): 1 for i in range(rules)})


def last_task(task: str) -> str:
    return f"tail -n 1 <records> | grep -q {shlex.quote(json.dumps({'task': task})[1:-1])}"


@given(parsers.parse('settings naming the cost check "{check_id}"'))
def given_cost_check_settings(workspace, settings_sections, check_id):
    settings_sections.setdefault("state-machine.workflow-review", {})["cost-check"] = check_id
    write_settings(workspace, settings_sections)


@given(parsers.parse('a cost check "{check_id}" that finds the task "{task}" costly with "{text}"'))
def given_cost_check_finding(workspace, settings_sections, check_id, task, text):
    write_check(workspace, check_id, f"if {last_task(task)}; then echo {shlex.quote(text)}; exit 1; fi")
    given_cost_check_settings(workspace, settings_sections, check_id)


@given(parsers.parse('a cost check "{check_id}" that finds the task "{task}" costly with {count:d} characters'))
def given_cost_check_printing(workspace, settings_sections, check_id, task, count):
    write_check(workspace, check_id, f"if {last_task(task)}; then head -c {count} /dev/zero | tr '\\0' x; exit 1; fi")
    given_cost_check_settings(workspace, settings_sections, check_id)


@given(parsers.parse('a cost check "{check_id}" that records that it ran'))
def given_cost_check_recording(workspace, settings_sections, tmp_path, check_id):
    write_check(workspace, check_id, record(tmp_path / "cost.log", check_id))
    given_cost_check_settings(workspace, settings_sections, check_id)


@given(parsers.parse('a cost check "{check_id}" that prints "{text}" and exits {code:d}'))
def given_cost_check_exiting(workspace, settings_sections, check_id, text, code):
    write_check(workspace, check_id, f"echo {shlex.quote(text)}; exit {code}")
    given_cost_check_settings(workspace, settings_sections, check_id)


@then(parsers.parse("the cost check has run {count:d} times"))
def then_cost_check_ran(tmp_path, count):
    log = tmp_path / "cost.log"
    got = log.read_text().splitlines() if log.exists() else []
    assert len(got) == count, f"got {got!r}"


@then(parsers.parse('the next action names the costly task "{task}" by the check "{check_id}" with "{text}"'))
def then_costly(run_result, task, check_id, text):
    got = next_action(run_result).get("costly", [])
    assert got == [{"task": task, "check": check_id, "output": text + "\n"}], f"got costly {got!r}"


@given("the default branch is checked out")
def given_default_branch(workspace, default_branch):
    given_branch_checked_out(workspace, default_branch)


@given(parsers.parse('the branch "{name}" is checked out'))
def given_branch_checked_out(workspace, name):
    subprocess.run(["git", "-C", str(workspace), "checkout", "-q", name], check=True)


@given("the agent has asked a human")
def given_asked(workspace, shampoo_binary, fake_bin):
    question = {
        "title": "How should pull requests be merged?",
        "background": "The task adds merging, and the docs name no method.",
        "decision": "Merge by squash",
        "alternatives": "A merge commit",
        "tradeoffs": "A linear history",
        "references": ["internal/merge.go:12"],
    }
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo ask", stdin=json.dumps(question))
    assert result.returncode == 0, (
        f"precondition failed: shampoo ask exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.parse("the agent has stopped after using {tokens:d} tokens"))
def given_stopped(workspace, shampoo_binary, fake_bin, tmp_path, tokens):
    transcript = tmp_path / "transcript.jsonl"
    usage = {"input_tokens": tokens, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0, "output_tokens": 0}
    transcript.write_text(json.dumps({"type": "assistant", "message": {"id": new_id(), "usage": usage}}) + "\n")
    hook_input = json.dumps({"hook_event_name": "Stop", "transcript_path": str(transcript)})
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo hook task", stdin=hook_input)
    assert result.returncode == 0 and "decision" not in json.loads(result.stdout), (
        f"precondition failed: shampoo hook task exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@then(parsers.parse('the record of the task "{task}" has the kind "{kind}"'))
def then_kind(workspace, task, kind):
    got = [line.get("kind") for line in merged_tasks(workspace) if line["task"] == task]
    assert got == [kind], f"got kinds {got!r}"


@then(parsers.parse('the record of the task "{task}" has no kind'))
def then_no_kind(workspace, task):
    got = ["kind" in line for line in merged_tasks(workspace) if line["task"] == task]
    assert got == [False], f"got {got!r}"


@then(parsers.re(r'the latest workflow review is recorded as raised for "(?P<reason>\w+)" by (?P<count>\d+) tasks? against a limit of (?P<limit>\d+)'))
def then_raised(workspace, reason, count, limit):
    got = recorded_reviews(workspace, "workflow")[-1].get("raised")
    measure = {"asked": "questions", "repaired": "repairs"}
    tasks = [line["task"] for line in merged_tasks(workspace) if reason not in measure or line[measure[reason]] > 0]
    assert len(tasks) == int(count), f"precondition failed: tasks {tasks!r}"
    assert got == [{"for": reason, "tasks": tasks, "count": int(count), "limit": int(limit)}], f"got raised {got!r}"


@then(parsers.parse('the effect on "{measure}" is "{verdict}" from {before:d} to {after:d}'))
def then_effect(run_result, measure, verdict, before, after):
    got = [entry for entry in next_action(run_result).get("effect", []) if entry["measure"] == measure]
    assert got == [{"measure": measure, "before": before, "after": after, "verdict": verdict}], f"got effect {got!r}"


@then("the next action tells no effect")
def then_no_effect(run_result):
    assert "effect" not in next_action(run_result), f"got {next_action(run_result)!r}"


@then(parsers.re(r"(?P<count>\d+) workflow reviews? (is|are) recorded as judged(?P<outcome>, failed|, not failed|)"))
def then_judged(workspace, count, outcome):
    got = [line.get("failed", False) for line in recorded_reviews(workspace, "judged")]
    assert got == [outcome == ", failed"] * int(count), f"got failed {got!r}"


@then(parsers.parse('there is no effect on "{measure}"'))
def then_no_effect_on(run_result, measure):
    measures = [entry["measure"] for entry in next_action(run_result)["effect"]]
    assert measure not in measures, f"got effect on {measures!r}"
