import json
import os
import secrets
import shutil
import subprocess
import sys
from pathlib import Path

import pytest
from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios("../../features/install.feature")

REPOSITORY = "toms74209200/shampoo"
SKILLS = ["shampoo-init", "shampoo-start"]

FAKE_CURL = """\
import json, sys
from pathlib import Path

release = json.loads(Path({release!r}).read_text())
args = sys.argv[1:]
url = next(arg for arg in args if arg.startswith("https://"))
if url == "https://api.github.com/repos/{repository}/releases/latest":
    if release["tag"] is None:
        sys.exit(22)
    print(json.dumps({{"tag_name": release["tag"], "draft": False}}, indent=2))
    sys.exit(0)
output = Path(args[args.index("-o") + 1])
if release["broken"] and url.endswith("/" + release["broken"]):
    output.write_text(url[: len(url) // 2])
    sys.exit(18)
output.write_text(url)
"""

FAKE_UNAME = """\
import sys

print({{"-s": {system!r}, "-m": {machine!r}}}[sys.argv[1]])
"""


def binary_url(tag: str, artifact: str) -> str:
    return f"https://github.com/{REPOSITORY}/releases/download/{tag}/{artifact}"


def skill_url(tag: str, skill: str) -> str:
    return f"https://raw.githubusercontent.com/{REPOSITORY}/{tag}/skills/{skill}/SKILL.md"


def write_command(directory: Path, name: str, source: str) -> None:
    command = directory / name
    command.write_text(f"#!{sys.executable}\n{source}")
    command.chmod(0o755)


def write_uname(directory: Path, system: str, machine: str) -> None:
    write_command(directory, "uname", FAKE_UNAME.format(system=system, machine=machine))


def change_release(stubs: Path, **values) -> None:
    release = stubs / "release.json"
    release.write_text(json.dumps({**json.loads(release.read_text()), **values}))


def installed_files(home: Path) -> dict:
    return {
        str(path.relative_to(home)): (path.stat().st_mode, path.read_bytes())
        for path in home.rglob("*")
        if path.is_file()
    }


@pytest.fixture
def stubs(tmp_path):
    directory = tmp_path / "stubs"
    directory.mkdir()
    release = directory / "release.json"
    release.write_text(json.dumps({"tag": None, "broken": None}))
    write_command(directory, "curl", FAKE_CURL.format(release=str(release), repository=REPOSITORY))
    write_uname(directory, "Linux", "x86_64")
    return directory


@pytest.fixture
def home(tmp_path):
    directory = tmp_path / "home"
    directory.mkdir()
    return directory


@pytest.fixture
def binary(home):
    return home / "bin" / "shampoo"


@pytest.fixture
def skills_dir(home):
    return home / "skills"


@pytest.fixture
def directories(binary, skills_dir):
    return {"INSTALL_DIR": str(binary.parent), "SKILLS_DIR": str(skills_dir)}


@pytest.fixture
def before():
    return {}


@given(parsers.parse('the platform is "{system}" on "{machine}"'))
def given_platform(stubs, system, machine):
    write_uname(stubs, system, machine)


@given(parsers.parse('the latest release is "{tag}"'))
def given_latest_release(stubs, tag):
    change_release(stubs, tag=tag)


@given("the lookup of the latest release fails")
def given_lookup_fails(stubs):
    change_release(stubs, tag=None)


@given(parsers.parse('the download of "{file}" fails partway'))
def given_download_fails(stubs, file):
    change_release(stubs, broken=file)


@given(parsers.parse('shampoo and its skills are installed from "{tag}"'))
def given_installed(binary, skills_dir, tag):
    binary.parent.mkdir()
    binary.write_text(binary_url(tag, "shampoo-linux-x86_64"))
    binary.chmod(0o755)
    for skill in SKILLS:
        (skills_dir / skill).mkdir(parents=True)
        (skills_dir / skill / "SKILL.md").write_text(skill_url(tag, skill))


@given(parsers.parse('another skill "{skill}" is installed'))
def given_another_skill(skills_dir, skill):
    (skills_dir / skill).mkdir(parents=True)
    (skills_dir / skill / "SKILL.md").write_text(secrets.token_hex(8))


@given("the installed binary is running")
def given_binary_running(request, binary):
    binary.parent.mkdir()
    shutil.copy(shutil.which("sleep"), binary)
    process = subprocess.Popen([str(binary), "300"])
    request.addfinalizer(process.wait)
    request.addfinalizer(process.kill)


@given("neither INSTALL_DIR nor SKILLS_DIR is set")
def given_no_directories(directories):
    directories.clear()


@when("I run the installer")
def when_running_installer(tmp_path, stubs, home, directories, before, run_result):
    before.update(installed_files(home))
    inherited = {name: value for name, value in os.environ.items() if name not in ("INSTALL_DIR", "SKILLS_DIR")}
    result = subprocess.run(
        ["bash", str(REPO_ROOT / "install.sh")],
        cwd=tmp_path,
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        timeout=60,
        env={
            **inherited,
            "PATH": f"{stubs}{os.pathsep}{os.environ['PATH']}",
            "HOME": str(home),
            **directories,
        },
    )
    run_result.update({"stdout": result.stdout, "stderr": result.stderr, "returncode": result.returncode})


@then("the installer fails")
def then_installer_fails(run_result):
    assert run_result["returncode"] != 0, f"stdout={run_result['stdout']!r}, stderr={run_result['stderr']!r}"


@then(parsers.parse('the installed binary is "{artifact}" of "{tag}"'))
def then_installed_binary(binary, artifact, tag):
    assert binary.read_bytes() == binary_url(tag, artifact).encode()
    assert os.access(binary, os.X_OK), f"{binary} is not executable"


@then(parsers.parse('the installed skill "{skill}" is of "{tag}"'))
def then_installed_skill(skills_dir, skill, tag):
    assert (skills_dir / skill / "SKILL.md").read_text() == skill_url(tag, skill)


@then(parsers.parse('"~/{path}" is the binary "{artifact}" of "{tag}"'))
def then_binary_at(home, path, artifact, tag):
    assert installed_files(home).get(path, (0, b""))[1] == binary_url(tag, artifact).encode(), list(installed_files(home))
    assert os.access(home / path, os.X_OK), f"{path} is not executable"


@then(parsers.parse('"~/{path}" is the skill "{skill}" of "{tag}"'))
def then_skill_at(home, path, skill, tag):
    assert installed_files(home).get(path, (0, b""))[1] == skill_url(tag, skill).encode(), list(installed_files(home))


@then("the installer left no other file")
def then_no_other_file(home, binary, skills_dir):
    expected = {binary, *(skills_dir / skill / "SKILL.md" for skill in SKILLS)}
    assert {home / name for name in installed_files(home)} == expected


@then(parsers.parse('the skill "{skill}" is unchanged'))
def then_skill_unchanged(home, skills_dir, before, skill):
    name = str((skills_dir / skill / "SKILL.md").relative_to(home))
    assert installed_files(home)[name] == before[name]


@then("what was installed is unchanged")
def then_installed_unchanged(home, before):
    assert installed_files(home) == before
