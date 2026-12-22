import json
import os
import secrets
import subprocess
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then

from conftest import next_action, run_shampoo, write_check, write_rule, write_settings
from test_pull_request import given_pushed_by_run, read_json, write_workflow
from test_review import must_finding, other_finding, record_review
from test_token_usage import statistics

scenarios("../../features/task-telemetry.feature")


def minutes_ago(minutes: int) -> str:
    return (datetime.now(timezone.utc) - timedelta(minutes=minutes)).isoformat(timespec="seconds").replace("+00:00", "Z")


@given(parsers.parse('a branch "{name}" created {minutes:d} minutes ago'))
def given_branch_created(workspace, name, minutes):
    subprocess.run(
        ["git", "-C", str(workspace), "switch", "-q", "-c", name],
        check=True,
        env={**os.environ, "GIT_COMMITTER_DATE": minutes_ago(minutes)},
    )


@given(parsers.parse('the reflog of the branch "{name}" is lost'))
def given_reflog_lost(workspace, name):
    (workspace / ".git" / "logs" / "refs" / "heads" / name).unlink()


@given(parsers.parse('a workflow "{name}" on pull requests'))
def given_workflow(workspace, name):
    write_workflow(workspace, name, "")


@given(parsers.parse("a pull request opened {minutes:d} minutes ago with the changes"))
def given_pull_request_opened(workspace, default_branch, gh_state, minutes):
    git = ["git", "-C", str(workspace)]
    subprocess.run([*git, "add", "-A"], check=True)
    subprocess.run([*git, "commit", "-q", "-m", "changes"], check=True)
    log = subprocess.run(
        [*git, "log", "--reverse", "--format=%H %cI", f"{default_branch}..HEAD"], check=True, capture_output=True, text=True
    ).stdout.split()
    files = subprocess.run(
        [*git, "diff", "--name-only", f"{default_branch}...HEAD"], check=True, capture_output=True, text=True
    ).stdout.split()
    (gh_state / "pr.json").write_text(json.dumps({
        "number": 1,
        "state": "OPEN",
        "baseRefName": default_branch,
        "createdAt": minutes_ago(minutes),
        "mergedAt": None,
        "commits": [{"oid": oid, "committedDate": date} for oid, date in zip(log[::2], log[1::2])],
        "files": [{"path": path} for path in files],
    }))


@given(parsers.parse("the pull request was merged {minutes:d} minutes ago"))
def given_pull_request_merged(gh_state, minutes):
    pull_request = read_json(gh_state / "pr.json")
    pull_request.update(state="MERGED", mergedAt=minutes_ago(minutes))
    (gh_state / "pr.json").write_text(json.dumps(pull_request))


@given(parsers.re(r'the workflow "(?P<workflow>[^"]+)" has (?P<result>succeeded|failed|been left action_required) from (?P<begun>\d+) to (?P<ended>\d+) minutes ago'))
def given_run(gh_state, workflow, result, begun, ended):
    now = datetime.now(timezone.utc).replace(microsecond=0)
    runs = read_json(gh_state / "runs.json")
    runs.append({
        "workflowName": workflow,
        "headSha": read_json(gh_state / "pr.json")["commits"][-1]["oid"],
        "status": "completed",
        "conclusion": {"succeeded": "success", "failed": "failure", "been left action_required": "action_required"}[result],
        "createdAt": (now - timedelta(minutes=int(begun))).isoformat(),
        "updatedAt": (now - timedelta(minutes=int(ended))).isoformat(),
        "url": f"https://github.example/runs/{secrets.token_hex(4)}",
    })
    (gh_state / "runs.json").write_text(json.dumps(runs))


@given("CI has pushed a commit to the pull request")
def given_ci_pushed(gh_state):
    given_pushed_by_run(gh_state)


@given(parsers.parse('"shampoo next" has said "{action}"'))
def given_next_said(workspace, shampoo_binary, fake_bin, action):
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo next")
    assert result.returncode == 0 and json.loads(result.stdout)["action"] == action, (
        f"precondition failed: shampoo next exited {result.returncode}: "
        f"stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.parse('the branch "{name}" is merged'))
def given_merged(workspace, default_branch, name):
    git = ["git", "-C", str(workspace)]
    subprocess.run([*git, "switch", "-q", default_branch], check=True)
    subprocess.run([*git, "merge", "-q", "--no-ff", "-m", f"Merge {name}", name], check=True)


@given("the review found nothing")
def given_review_found_nothing(workspace, shampoo_binary, fake_bin):
    record_review(workspace, shampoo_binary, fake_bin, [])


@given(parsers.parse('the review found a must finding on policy "{policy_id}" and a nit finding'))
def given_review_found(workspace, shampoo_binary, fake_bin, last_change, policy_id):
    findings = [must_finding(last_change, policy_id, secrets.token_hex(4)), other_finding("nit", secrets.token_hex(4))]
    record_review(workspace, shampoo_binary, fake_bin, findings)


@given(parsers.parse('the review found a must finding on policy "{policy_id}" repeating the finding {finding_id:d}'))
def given_review_repeated(workspace, shampoo_binary, fake_bin, last_change, policy_id, finding_id):
    finding = {**must_finding(last_change, policy_id, secrets.token_hex(4)), "repeats": finding_id}
    record_review(workspace, shampoo_binary, fake_bin, [finding])


def settle(workspace: Path, shampoo_binary: Path, fake_bin: Path, command: str, stdin: str = "") -> None:
    result = run_shampoo(workspace, shampoo_binary, fake_bin, command, stdin=stdin)
    assert result.returncode == 0, (
        f"precondition failed: {command} exited {result.returncode}: stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.parse("the finding {finding_id:d} is disputed"))
def given_disputed(workspace, shampoo_binary, fake_bin, finding_id):
    settle(workspace, shampoo_binary, fake_bin, f"shampoo review --dispute {finding_id}", json.dumps({"reason": secrets.token_hex(4)}))


@given(parsers.parse('the finding {finding_id:d} is resolved as "{resolution}"'))
def given_resolved(workspace, shampoo_binary, fake_bin, finding_id, resolution):
    settle(workspace, shampoo_binary, fake_bin, f"shampoo review --resolve {finding_id} {resolution}")


@given(parsers.parse('a rule "{rule_id}" guarding {transition:w} with check "{check_id}" judging exit {code:d} as a workflow failure'))
def given_named_rule(workspace, rule_id, transition, check_id, code):
    write_rule(
        workspace, rule_id, transition, check_id, judge=f'{{ exit = {{ {code} = "workflow-failure", other = "task-failure" }} }}'
    )


@given(parsers.parse('a cost check "{check_id}" that finds a task with a "{field}" of {minutes:d} costly'))
def given_cost_check(workspace, settings_sections, check_id, field, minutes):
    write_check(workspace, check_id, f"if tail -n 1 <records> | grep -q '\"{field}\":{minutes},'; then echo costly; exit 1; fi")
    settings_sections.setdefault("state-machine.workflow-review", {})["cost-check"] = check_id
    write_settings(workspace, settings_sections)


def then_field(workspace: Path, task: str, field: str, want) -> None:
    got = [line.get(field) for line in statistics(workspace, task)]
    assert got == [want], f"got {field} {got!r}"


@then(parsers.parse('the statistics of task "{task}" have a "{field}" of {minutes:d}'))
def then_minutes(workspace, task, field, minutes):
    then_field(workspace, task, field, minutes)


@then(parsers.parse('the statistics of task "{task}" have no "{field}"'))
def then_no_field(workspace, task, field):
    lines = statistics(workspace, task)
    assert len(lines) == 1 and field not in lines[0], f"got statistics {lines!r}"


@then(parsers.re(r'the statistics of task "(?P<task>[^"]+)" have the "(?P<field>[^"]+)" (?P<counts>\{.*\})'))
def then_counts(workspace, task, field, counts):
    then_field(workspace, task, field, json.loads(counts))


@then(parsers.parse('the next action names the costly task "{task}"'))
def then_costly(run_result, task):
    got = [costly["task"] for costly in next_action(run_result).get("costly", [])]
    assert got == [task], f"got costly {got!r}"


def ledger(workspace: Path) -> Path:
    return workspace / ".git" / "shampoo" / "ledger.jsonl"


@given("the ledger is as it was left", target_fixture="ledger_left")
def given_ledger_left(workspace):
    left = ledger(workspace).stat()
    return left.st_ino, left.st_mtime_ns


@then("the ledger has not been written")
def then_ledger_not_written(workspace, ledger_left):
    got = ledger(workspace).stat()
    assert (got.st_ino, got.st_mtime_ns) == ledger_left, "the ledger was written"


@then("there is no ledger")
def then_no_ledger(workspace):
    got = [path.name for path in ledger(workspace).parent.glob("ledger.jsonl*")]
    assert got == [], f"got {got!r}"
