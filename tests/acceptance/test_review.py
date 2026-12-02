import json
import secrets
import string
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import next_action, run_shampoo, write_settings

scenarios("../../features/review.feature")

SEVERITY = r"(?P<severity>task|imo|nit)"


def findings_input(findings: list) -> str:
    return json.dumps({"findings": findings})


def must_finding(last_change: dict, policy_id: str, evidence: str) -> dict:
    return {
        "severity": "must",
        "policy": policy_id,
        "at": [{"file": last_change["file"], "line": last_change["line"]}],
        "evidence": evidence,
        "fix": secrets.token_hex(4),
    }


def other_finding(severity: str, text: str) -> dict:
    return {
        "task": {"severity": "task", "title": text, "cases": [secrets.token_hex(4)]},
        "imo": {"severity": "imo", "alternative": text, "tradeoff": secrets.token_hex(4)},
        "nit": {"severity": "nit", "fix": text},
    }[severity]


def text_of(finding: dict):
    return finding.get({"must": "evidence", "task": "title", "imo": "alternative", "nit": "fix"}.get(finding.get("severity"), ""))


@given(parsers.parse('settings requiring "{key}" "{value}" of the review'))
def given_review_requirement(workspace, settings_sections, key, value):
    settings_sections.setdefault("state-machine.review.requirements", {})[key] = value
    write_settings(workspace, settings_sections)


def record_review(workspace, shampoo_binary, fake_bin, findings: list) -> None:
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo review", stdin=findings_input(findings))
    assert result.returncode in (0, 3, 4), (
        f"precondition failed: shampoo review exited {result.returncode}: "
        f"stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.re(r'the review found a must finding "(?P<evidence>[^"]+)" on policy "(?P<policy_id>[^"]+)"'))
def given_review_found(workspace, shampoo_binary, fake_bin, last_change, evidence, policy_id):
    record_review(workspace, shampoo_binary, fake_bin, [must_finding(last_change, policy_id, evidence)])


@given(parsers.re(r'the review found (?P<count>\d+) must findings? on policy "(?P<policy_id>[^"]+)"'))
def given_review_found_count(workspace, shampoo_binary, fake_bin, last_change, count, policy_id):
    findings = [must_finding(last_change, policy_id, f"finding {i}") for i in range(int(count))]
    record_review(workspace, shampoo_binary, fake_bin, findings)


@given(parsers.re(
    r'the review found a must finding "(?P<evidence>[^"]+)" on policy "(?P<policy_id>[^"]+)" '
    r'and a nit finding "(?P<fix>[^"]+)"'
))
def given_review_found_must_and_nit(workspace, shampoo_binary, fake_bin, last_change, evidence, policy_id, fix):
    findings = [must_finding(last_change, policy_id, evidence), other_finding("nit", fix)]
    record_review(workspace, shampoo_binary, fake_bin, findings)


@given(parsers.re(
    r'the review found (?P<count>\d+) must findings? on policy "(?P<policy_id>[^"]+)" '
    r'and (?P<nits>\d+) nit findings'
))
def given_review_found_musts_and_nits(workspace, shampoo_binary, fake_bin, last_change, count, policy_id, nits):
    findings = [must_finding(last_change, policy_id, f"finding {i}") for i in range(int(count))]
    findings += [other_finding("nit", f"nit {i}") for i in range(int(nits))]
    record_review(workspace, shampoo_binary, fake_bin, findings)


@given(parsers.re(rf'the review found a {SEVERITY} finding "(?P<text>[^"]+)"'))
def given_review_found_other(workspace, shampoo_binary, fake_bin, severity, text):
    record_review(workspace, shampoo_binary, fake_bin, [other_finding(severity, text)])


@given(parsers.parse("the finding {finding_id:d} is resolved as {resolution}"))
def given_finding_resolved(workspace, shampoo_binary, fake_bin, finding_id, resolution):
    result = run_shampoo(workspace, shampoo_binary, fake_bin, f"shampoo review --resolve {finding_id} {resolution}")
    assert result.returncode == 0, (
        f"precondition failed: shampoo review --resolve exited {result.returncode}: "
        f"stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@given(parsers.parse("settings allowing {count:d} reviews whose findings do not drop"))
def given_review_attempts(workspace, settings_sections, count):
    settings_sections.setdefault("state-machine.review", {})["max-failed-attempts"] = count
    write_settings(workspace, settings_sections)


@given(parsers.parse("settings allowing {count:d} reviews of a task"))
def given_review_limit(workspace, settings_sections, count):
    settings_sections.setdefault("state-machine.review", {})["max-reviews"] = count
    write_settings(workspace, settings_sections)


@given("the review found nothing")
def given_review_found_nothing(workspace, shampoo_binary, fake_bin):
    record_review(workspace, shampoo_binary, fake_bin, [])


def run_review(workspace, shampoo_binary, fake_bin, run_result, findings: list) -> None:
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo review", stdin=findings_input(findings))
    run_result.update({"stdout": result.stdout, "stderr": result.stderr, "returncode": result.returncode})


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)"'))
def when_reviewing(workspace, shampoo_binary, fake_bin, run_result, last_change, policy_id):
    run_review(workspace, shampoo_binary, fake_bin, run_result, [must_finding(last_change, policy_id, secrets.token_hex(4))])


def finding_of(severity: str, last_change: dict) -> dict:
    if severity == "must":
        return must_finding(last_change, "functions", secrets.token_hex(4))
    return other_finding(severity, secrets.token_hex(4))


@when(parsers.re(r'I run "shampoo review" with an? (?P<severity>must|task|imo|nit) finding without "(?P<field>[^"]+)"'))
def when_reviewing_without(workspace, shampoo_binary, fake_bin, run_result, last_change, severity, field):
    finding = finding_of(severity, last_change)
    del finding[field]
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with an? (?P<severity>must|task|imo|nit) finding with "(?P<field>[^"]+)"'))
def when_reviewing_with(workspace, shampoo_binary, fake_bin, run_result, last_change, severity, field):
    finding = {**finding_of(severity, last_change), field: secrets.token_hex(4)}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with a finding of severity "(?P<severity>[^"]+)"'))
def when_reviewing_severity(workspace, shampoo_binary, fake_bin, run_result, severity):
    run_review(workspace, shampoo_binary, fake_bin, run_result, [{"severity": severity, "fix": secrets.token_hex(4)}])


@when(parsers.re(
    r'I run "shampoo review" with a nit finding without "(?P<nit_field>[^"]+)" '
    r'and an imo finding without "(?P<imo_field>[^"]+)"'
))
def when_reviewing_two_violations(workspace, shampoo_binary, fake_bin, run_result, nit_field, imo_field):
    nit = other_finding("nit", secrets.token_hex(4))
    imo = other_finding("imo", secrets.token_hex(4))
    del nit[nit_field]
    del imo[imo_field]
    run_review(workspace, shampoo_binary, fake_bin, run_result, [nit, imo])


@given(parsers.parse("settings limiting the text of a finding to {count:d} characters"))
def given_text_limit(workspace, settings_sections, count):
    settings_sections.setdefault("state-machine.review.findings", {})["max-comment-length"] = count
    write_settings(workspace, settings_sections)


@given("settings not rejecting late must findings")
def given_late_must_allowed(workspace, settings_sections):
    settings_sections.setdefault("state-machine.review.findings", {})["no-late-must"] = False
    write_settings(workspace, settings_sections)


@given(parsers.parse('settings using the severities "{severities}"'))
def given_severities(workspace, settings_sections, severities):
    settings_sections.setdefault("state-machine.review", {})["severities"] = severities.split(", ")
    write_settings(workspace, settings_sections)


@given(parsers.parse('a removed line {line:d} of "{path}"'))
def given_removed_line(workspace, line, path):
    file = workspace / path
    lines = file.read_text().splitlines(keepends=True)
    del lines[line - 1]
    file.write_text("".join(lines))


def text_of_length(count: int) -> str:
    return "".join(secrets.choice(string.ascii_letters) for _ in range(count))


@when(parsers.re(
    r'I run "shampoo review" with an? (?P<severity>must|task|imo|nit) finding '
    r'whose "(?P<field>[^"]+)" has (?P<count>\d+) characters'
))
def when_reviewing_text_of_length(workspace, shampoo_binary, fake_bin, run_result, last_change, severity, field, count):
    text = text_of_length(int(count))
    finding = {**finding_of(severity, last_change), field: [text] if field == "cases" else text}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with an? (?P<severity>task|imo|nit) finding'))
def when_reviewing_other(workspace, shampoo_binary, fake_bin, run_result, severity):
    run_review(workspace, shampoo_binary, fake_bin, run_result, [other_finding(severity, secrets.token_hex(4))])


def must_at(policy_id: str, location: dict) -> dict:
    return {"severity": "must", "policy": policy_id, "at": [location], "evidence": secrets.token_hex(4), "fix": secrets.token_hex(4)}


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)"'))
def when_reviewing_at_line(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path):
    run_review(workspace, shampoo_binary, fake_bin, run_result, [must_at(policy_id, {"file": path, "line": int(line)})])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at lines (?P<first>\d+) and (?P<second>\d+) of "(?P<path>[^"]+)"'))
def when_reviewing_at_lines(workspace, shampoo_binary, fake_bin, run_result, policy_id, first, second, path):
    finding = must_at(policy_id, {"file": path, "line": int(first)})
    finding["at"].append({"file": path, "line": int(second)})
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at the removed line (?P<line>\d+) of "(?P<path>[^"]+)"'))
def when_reviewing_at_removed_line(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path):
    location = {"file": path, "line": int(line), "side": "old"}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [must_at(policy_id, location)])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at the (?P<which>first|latest) commit'))
def when_reviewing_at_commit(workspace, shampoo_binary, fake_bin, run_result, policy_id, which):
    git = ["git", "-C", str(workspace)]
    commits = subprocess.run([*git, "rev-list", "--reverse", "HEAD"], check=True, capture_output=True, text=True).stdout.split()
    commit = commits[0] if which == "first" else commits[-1]
    run_review(workspace, shampoo_binary, fake_bin, run_result, [must_at(policy_id, {"commit": commit})])


@then(parsers.parse('the next action has the policies "{policy_ids}"'))
def then_policies(run_result, policy_ids):
    got = next_action(run_result).get("policies")
    assert got == policy_ids.split(", "), f"got policies {got!r}"


@then(parsers.parse('the next action has the requirement "{key}" "{value}"'))
def then_requirement(run_result, key, value):
    got = next_action(run_result).get("requirements", {}).get(key)
    assert got == value, f"got requirement {key} {got!r}"


@then(parsers.parse('the next action has the severities "{severities}"'))
def then_severities(run_result, severities):
    got = [s.get("severity") for s in next_action(run_result).get("severities", [])]
    assert got == severities.split(", "), f"got severities {got!r}"


@then(parsers.parse('the next action has the severity "{severity}" with the fields "{fields}"'))
def then_severity_fields(run_result, severity, fields):
    got = [s.get("fields") for s in next_action(run_result).get("severities", []) if s.get("severity") == severity]
    assert got == [fields.split(", ")], f"got fields {got!r} of {severity}"


@then(parsers.re(r'the next action has the must finding "(?P<evidence>[^"]+)" on policy "(?P<policy_id>[^"]+)"'))
def then_must_finding(run_result, evidence, policy_id):
    findings = next_action(run_result).get("findings") or []
    got = [f for f in findings if f.get("severity") == "must" and f.get("policy") == policy_id and f.get("evidence") == evidence]
    assert len(got) == 1, f"got findings {findings!r}"


@then(parsers.re(rf'the next action has the {SEVERITY} finding "(?P<text>[^"]+)" with id (?P<finding_id>\d+)'))
def then_other_finding(run_result, severity, text, finding_id):
    findings = next_action(run_result).get("findings") or []
    got = [f for f in findings if f.get("severity") == severity and text_of(f) == text and f.get("id") == int(finding_id)]
    assert len(got) == 1, f"got findings {findings!r}"


@then("the next action has no findings")
def then_no_findings(run_result):
    got = next_action(run_result).get("findings")
    assert not got, f"got findings {got!r}"


@then("the review is not recorded")
def then_review_not_recorded(workspace, shampoo_binary, fake_bin, gh_state):
    (gh_state / "pr.json").unlink(missing_ok=True)
    result = run_shampoo(workspace, shampoo_binary, fake_bin, "shampoo next")
    got = json.loads(result.stdout).get("action")
    assert got == "review", f"expected the review still to be asked for, got {got!r}: stderr={result.stderr!r}"


@given("the commits are made again with the same tree")
def given_commits_remade(workspace):
    subprocess.run(["git", "-C", str(workspace), "commit", "--amend", "--quiet", "--message", "made again"], check=True)


@given("the commits are squashed")
def given_commits_squashed(workspace, default_branch):
    git = ["git", "-C", str(workspace)]
    subprocess.run([*git, "reset", "--soft", default_branch], check=True)
    subprocess.run([*git, "commit", "--quiet", "--message", "squashed"], check=True)


def change_of(workspace, run_result) -> str:
    change = next_action(run_result).get("change") or {}
    result = subprocess.run(
        ["git", "-C", str(workspace), "diff", "--name-only", change.get("from", ""), change.get("to", "")],
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, f"cannot diff the change {change!r}: {result.stderr!r}"
    return result.stdout


@then(parsers.parse('the change of the next action shows "{path}"'))
def then_change_shows(workspace, run_result, path):
    got = change_of(workspace, run_result)
    assert path in got.splitlines(), f"got changed files {got!r}"


@then(parsers.parse('the change of the next action does not show "{path}"'))
def then_change_does_not_show(workspace, run_result, path):
    got = change_of(workspace, run_result)
    assert path not in got.splitlines(), f"got changed files {got!r}"


@then(parsers.re(rf'the next action has the {SEVERITY} finding "(?P<text>[^"]+)" resolved as (?P<resolution>accepted|declined)'))
def then_other_finding_resolved(run_result, severity, text, resolution):
    findings = next_action(run_result).get("findings") or []
    got = [f for f in findings if f.get("severity") == severity and text_of(f) == text and f.get("resolution") == resolution]
    assert len(got) == 1, f"got findings {findings!r}"


@then("the prompt of the next action contains the change of the next action")
def then_prompt_contains_change(run_result):
    action = next_action(run_result)
    change = action.get("change") or {}
    command = f"git diff {change.get('from')} {change.get('to')}"
    assert command in action.get("prompt", ""), f"expected {command!r} in the prompt {action.get('prompt')!r}"


@then(parsers.parse('the prompt of the next action contains "{text}"'))
def then_prompt_contains(run_result, text):
    got = next_action(run_result).get("prompt", "")
    assert text in got, f"expected {text!r} in the prompt {got!r}"


@then(parsers.parse('the prompt of the next action does not contain "{text}"'))
def then_prompt_does_not_contain(run_result, text):
    got = next_action(run_result).get("prompt", "")
    assert text not in got, f"expected no {text!r} in the prompt {got!r}"


def dispute(workspace, shampoo_binary, fake_bin, finding_id: int, reason: str):
    return run_shampoo(workspace, shampoo_binary, fake_bin, f"shampoo review --dispute {finding_id}", stdin=json.dumps({"reason": reason}))


@given(parsers.parse('the finding {finding_id:d} is disputed because "{reason}"'))
def given_finding_disputed(workspace, shampoo_binary, fake_bin, finding_id, reason):
    result = dispute(workspace, shampoo_binary, fake_bin, finding_id, reason)
    assert result.returncode == 0, (
        f"precondition failed: shampoo review --dispute exited {result.returncode}: "
        f"stdout={result.stdout!r}, stderr={result.stderr!r}"
    )


@when(parsers.parse('I run "shampoo review --dispute {finding_id:d}" because "{reason}"'))
def when_disputing(workspace, shampoo_binary, fake_bin, run_result, finding_id, reason):
    result = dispute(workspace, shampoo_binary, fake_bin, finding_id, reason)
    run_result.update({"stdout": result.stdout, "stderr": result.stderr, "returncode": result.returncode})


@when(parsers.parse('I run "shampoo review --dispute {finding_id:d}" without a reason'))
def when_disputing_without_reason(workspace, shampoo_binary, fake_bin, run_result, finding_id):
    result = dispute(workspace, shampoo_binary, fake_bin, finding_id, "")
    run_result.update({"stdout": result.stdout, "stderr": result.stderr, "returncode": result.returncode})


def repeating(last_change: dict, policy_id: str, finding_id: int) -> dict:
    return {**must_finding(last_change, policy_id, secrets.token_hex(4)), "repeats": finding_id}


@given(parsers.re(r'the review found a must finding on policy "(?P<policy_id>[^"]+)" repeating the finding (?P<finding_id>\d+)'))
def given_review_found_repeating(workspace, shampoo_binary, fake_bin, last_change, policy_id, finding_id):
    record_review(workspace, shampoo_binary, fake_bin, [repeating(last_change, policy_id, int(finding_id))])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" repeating the finding (?P<finding_id>\d+)'))
def when_reviewing_repeating(workspace, shampoo_binary, fake_bin, run_result, last_change, policy_id, finding_id):
    run_review(workspace, shampoo_binary, fake_bin, run_result, [repeating(last_change, policy_id, int(finding_id))])


@then(parsers.re(r'the next action has the must finding "(?P<evidence>[^"]+)" disputed because "(?P<reason>[^"]+)"'))
def then_must_finding_disputed(run_result, evidence, reason):
    findings = next_action(run_result).get("findings") or []
    got = [f for f in findings if f.get("severity") == "must" and f.get("evidence") == evidence and f.get("dispute") == reason]
    assert len(got) == 1, f"got findings {findings!r}"


@when(parsers.re(rf'I run "shampoo review" with an? {SEVERITY} finding repeating the finding (?P<finding_id>\d+)'))
def when_reviewing_other_repeating(workspace, shampoo_binary, fake_bin, run_result, severity, finding_id):
    finding = {**other_finding(severity, secrets.token_hex(4)), "repeats": int(finding_id)}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(
    r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" '
    r'caused by line (?P<cause_line>\d+) of "(?P<cause_path>[^"]+)"'
))
def when_reviewing_caused(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path, cause_line, cause_path):
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": [{"file": cause_path, "line": int(cause_line)}]}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(rf'I run "shampoo review" with an? {SEVERITY} finding caused by line (?P<cause_line>\d+) of "(?P<cause_path>[^"]+)"'))
def when_reviewing_other_caused(workspace, shampoo_binary, fake_bin, run_result, severity, cause_line, cause_path):
    finding = {**other_finding(severity, secrets.token_hex(4)), "caused_by": [{"file": cause_path, "line": int(cause_line)}]}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(
    r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" '
    r'caused by line (?P<first_line>\d+) of "(?P<first_path>[^"]+)" and line (?P<second_line>\d+) of "(?P<second_path>[^"]+)"'
))
def when_reviewing_caused_twice(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path, first_line, first_path, second_line, second_path):
    causes = [{"file": first_path, "line": int(first_line)}, {"file": second_path, "line": int(second_line)}]
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": causes}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" with an empty cause'))
def when_reviewing_empty_cause(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path):
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": []}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" caused by the latest commit'))
def when_reviewing_caused_by_commit(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path):
    commit = subprocess.run(["git", "-C", str(workspace), "rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": [{"commit": commit}]}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(
    r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" '
    r'caused by the removed line (?P<cause_line>\d+) of "(?P<cause_path>[^"]+)"'
))
def when_reviewing_caused_by_removed(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path, cause_line, cause_path):
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": [{"file": cause_path, "line": int(cause_line), "side": "old"}]}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])


@when(parsers.re(
    r'I run "shampoo review" with a must finding on policy "(?P<policy_id>[^"]+)" at line (?P<line>\d+) of "(?P<path>[^"]+)" '
    r'caused by line (?P<cause_line>\d+) of "(?P<cause_path>[^"]+)" repeating the finding (?P<finding_id>\d+)'
))
def when_reviewing_caused_repeating(workspace, shampoo_binary, fake_bin, run_result, policy_id, line, path, cause_line, cause_path, finding_id):
    finding = {**must_at(policy_id, {"file": path, "line": int(line)}), "caused_by": [{"file": cause_path, "line": int(cause_line)}], "repeats": int(finding_id)}
    run_review(workspace, shampoo_binary, fake_bin, run_result, [finding])
