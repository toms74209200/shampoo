import json
import re
import secrets
import subprocess
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then

from conftest import next_action, write_settings

scenarios("../../features/pull-request.feature")

def read_json(path: Path):
    return json.loads(path.read_text())


def write_workflow(workspace: Path, name: str, filters: str) -> None:
    workflows = workspace / ".github" / "workflows"
    workflows.mkdir(parents=True, exist_ok=True)
    (workflows / f"{name}.yml").write_text(
        f"name: {name}\n"
        "on:\n"
        "  pull_request:\n"
        f"{filters}"
        "jobs:\n"
        "  check:\n"
        "    runs-on: ubuntu-latest\n"
        "    steps:\n"
        "      - run: 'true'\n"
    )


@given(parsers.parse('a workflow "{name}" on pull requests to paths "{paths}"'))
def given_workflow_paths(workspace, name, paths):
    write_workflow(workspace, name, f"    paths:\n      - '{paths}'\n")


@given(parsers.parse('a workflow "{name}" on pull requests'))
def given_workflow(workspace, name):
    write_workflow(workspace, name, "")


@given(parsers.parse('settings merging by "{method}"'))
def given_merge_method(workspace, settings_sections, method):
    settings_sections.setdefault("orchestrator", {})["merge"] = method
    write_settings(workspace, settings_sections)


@given(parsers.parse("settings waiting at most {minutes:d} minutes for checks"))
def given_max_wait(workspace, settings_sections, minutes):
    settings_sections.setdefault("orchestrator", {})["max-wait-minutes"] = minutes
    write_settings(workspace, settings_sections)


@given("a pull request is open for the branch")
def given_pull_request(workspace, default_branch, gh_state):
    git = ["git", "-C", str(workspace)]
    log = subprocess.run(
        [*git, "log", "--reverse", "--format=%H %cI", f"{default_branch}..HEAD"],
        check=True, capture_output=True, text=True,
    ).stdout.split()
    files = subprocess.run(
        [*git, "diff", "--name-only", f"{default_branch}...HEAD"],
        check=True, capture_output=True, text=True,
    ).stdout.split()
    commits = [{"oid": oid, "committedDate": date} for oid, date in zip(log[::2], log[1::2])]
    (gh_state / "pr.json").write_text(json.dumps({
        "number": 1,
        "state": "OPEN",
        "baseRefName": default_branch,
        "headRefOid": commits[-1]["oid"],
        "commits": commits,
        "files": [{"path": path} for path in files],
    }))


def add_run(gh_state: Path, workflow: str, status: str, conclusion: str, running_for: int = 0) -> None:
    pull_request = read_json(gh_state / "pr.json")
    runs = read_json(gh_state / "runs.json")
    run_id = len(runs) + 1
    created = datetime.now(timezone.utc) + timedelta(seconds=run_id)
    runs.append({
        "databaseId": run_id,
        "workflowName": workflow,
        "headSha": pull_request["commits"][-1]["oid"],
        "status": status,
        "conclusion": conclusion,
        "createdAt": created.isoformat(timespec="seconds").replace("+00:00", "Z"),
        "url": f"https://github.example/runs/{run_id}-{secrets.token_hex(4)}",
        "running_for": running_for,
    })
    (gh_state / "runs.json").write_text(json.dumps(runs))


@given(parsers.parse('the workflow "{workflow}" is running on the latest commit'))
def given_run_in_progress(gh_state, workflow):
    add_run(gh_state, workflow, "in_progress", "")


@given(parsers.parse('the workflow "{workflow}" has succeeded on the latest commit'))
def given_run_succeeded(gh_state, workflow):
    add_run(gh_state, workflow, "completed", "success")


@given(parsers.parse('the workflow "{workflow}" has failed on the latest commit'))
def given_run_failed(gh_state, workflow):
    add_run(gh_state, workflow, "completed", "failure")


@given(parsers.parse('the workflow "{workflow}" did not execute on the latest commit'))
def given_run_not_executed(gh_state, workflow):
    add_run(gh_state, workflow, "completed", "action_required")


@given(parsers.parse('the workflow "{workflow}" is running for the first {lists:d} lists of runs, then has concluded "{conclusion}"'))
def given_run_concluding(gh_state, workflow, lists, conclusion):
    add_run(gh_state, workflow, "completed", conclusion, running_for=lists)


@given(parsers.parse("listing the runs fails after {lists:d} lists"))
def given_lists_failing(gh_state, lists):
    (gh_state / "lists-until-failure").write_text(str(lists))


@given(parsers.parse('"gh {command}" fails'))
def given_gh_failing(gh_state, command):
    (gh_state / "failing").write_text(command)


@given(parsers.parse('the intervals of the wait are scaled by "{scale}"'))
def given_wait_scale(environment, scale):
    environment["SHAMPOO_WAIT_SCALE"] = scale


@given(parsers.parse("the latest commit of the pull request was made {seconds:d} seconds ago"))
def given_commit_age(gh_state, seconds):
    pull_request = read_json(gh_state / "pr.json")
    made = datetime.now(timezone.utc) - timedelta(seconds=seconds)
    pull_request["commits"][-1]["committedDate"] = made.isoformat().replace("+00:00", "Z")
    (gh_state / "pr.json").write_text(json.dumps(pull_request))


@given("the run pushed a commit to the pull request")
def given_pushed_by_run(gh_state):
    pull_request = read_json(gh_state / "pr.json")
    oid = secrets.token_hex(20)
    pull_request["commits"].append({
        "oid": oid,
        "committedDate": datetime.now(timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z"),
    })
    pull_request["headRefOid"] = oid
    pull_request["files"].append({"path": f"features/{secrets.token_hex(4)}.feature"})
    (gh_state / "pr.json").write_text(json.dumps(pull_request))


@then(parsers.parse('the next action names the failed workflow "{workflow}" with its run\'s URL'))
def then_failed_workflow(run_result, gh_state, workflow):
    runs = [run for run in read_json(gh_state / "runs.json") if run["workflowName"] == workflow]
    failures = next_action(run_result).get("failures")
    assert failures == [{"workflow": workflow, "url": runs[-1]["url"]}], f"got failures {failures!r}"


@then(parsers.parse('the pull request is merged with "{flag}"'))
def then_merged_with(gh_state, flag):
    merges = gh_state / "merges.log"
    assert merges.exists(), "the pull request was not merged"
    assert flag in merges.read_text().split(), f"expected {flag!r} in {merges.read_text()!r}"


@then("the pull request is not merged")
def then_not_merged(gh_state):
    merges = gh_state / "merges.log"
    assert not merges.exists(), f"the pull request was merged: {merges.read_text()!r}"


@then(parsers.parse('stderr has {count:d} lines, each naming "{name}"'))
def then_stderr_lines_naming(run_result, count, name):
    lines = run_result["stderr"].splitlines()
    assert len(lines) == count and all(re.search(rf"\b{re.escape(name)}\b", line) for line in lines), f"got {run_result['stderr']!r}"


GO_DURATION = re.compile(r"(?<![\w.])(?:\d+(?:\.\d+)?(?:h|ms|µs|ns|m|s))+(?!\w)")


def seconds(duration: str) -> float:
    units = {"h": 3600, "m": 60, "s": 1, "ms": 1e-3, "µs": 1e-6, "ns": 1e-9}
    return sum(float(amount) * units[unit] for amount, unit in re.findall(r"(\d+(?:\.\d+)?)(h|ms|µs|ns|m|s)", duration))


@then(parsers.parse("stderr has {count:d} lines saying when it checks again"))
def then_stderr_rounds(run_result, count):
    rounds = [line for line in run_result["stderr"].splitlines() if GO_DURATION.search(line)]
    assert len(rounds) == count, f"got {run_result['stderr']!r}"


@then("stderr names, one line a round, an interval within these bounds times the scale:")
def then_intervals_within(run_result, environment, datatable):
    scale = float(environment["SHAMPOO_WAIT_SCALE"])
    lines = run_result["stderr"].splitlines()
    bounds = datatable[1:]
    assert len(lines) == len(bounds), f"got {run_result['stderr']!r}"
    for line, (round_, least, most) in zip(lines, bounds):
        (interval,) = GO_DURATION.findall(line)
        low, high = seconds(least) * scale - 1e-6, seconds(most) * scale + 1e-6
        assert low <= seconds(interval) <= high, f"round {round_}: {interval} is not within {least} and {most}"
