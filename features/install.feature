Feature: Install shampoo
  `install.sh` installs the binary for the platform and the skills shampoo
  provides, all from the latest release, so that a skill never names a
  command the binary does not have. It writes no file of anything else.
  When a download fails, what was installed before stays as it was.

  @sha:759ab4616c41
  Scenario Outline: The binary of the platform and the skills are installed from the latest release
    Given the platform is "<system>" on "<machine>"
    And the latest release is "v1.2.3"
    When I run the installer
    Then the exit code is 0
    And the installed binary is "<artifact>" of "v1.2.3"
    And the installed skill "shampoo-init" is of "v1.2.3"
    And the installed skill "shampoo-start" is of "v1.2.3"
    And the installer left no other file

    Examples:
      | system | machine | artifact              |
      | Linux  | x86_64  | shampoo-linux-x86_64  |
      | Linux  | aarch64 | shampoo-linux-aarch64 |
      | Darwin | arm64   | shampoo-macos-aarch64 |

  @skip
  @sha:2383fb76ddbf
  Scenario: The default directories are used when none is set
    Given the latest release is "v1.2.3"
    And neither INSTALL_DIR nor SKILLS_DIR is set
    When I run the installer
    Then the exit code is 0
    And "~/.local/bin/shampoo" is the binary "shampoo-linux-x86_64" of "v1.2.3"
    And "~/.claude/skills/shampoo-init/SKILL.md" is the skill "shampoo-init" of "v1.2.3"
    And "~/.claude/skills/shampoo-start/SKILL.md" is the skill "shampoo-start" of "v1.2.3"

  @sha:7315cd1e9335
  Scenario: Only the skills of shampoo are overwritten
    Given the latest release is "v1.2.3"
    And shampoo and its skills are installed from "v1.2.2"
    And another skill "my-skill" is installed
    When I run the installer
    Then the exit code is 0
    And the installed skill "shampoo-init" is of "v1.2.3"
    And the installed skill "shampoo-start" is of "v1.2.3"
    And the skill "my-skill" is unchanged

  @sha:5856049e47f5
  Scenario: A binary that is running is replaced
    Given the latest release is "v1.2.3"
    And the installed binary is running
    When I run the installer
    Then the exit code is 0
    And the installed binary is "shampoo-linux-x86_64" of "v1.2.3"

  @sha:1bbe7d40caa2
  Scenario: A failed lookup of the latest release installs nothing
    Given shampoo and its skills are installed from "v1.2.2"
    And the lookup of the latest release fails
    When I run the installer
    Then the exit code is 1
    And stderr contains "Failed to fetch latest release tag"
    And what was installed is unchanged

  @sha:b46201ec85c2
  Scenario Outline: A download that fails partway changes nothing installed
    Given the latest release is "v1.2.3"
    And shampoo and its skills are installed from "v1.2.2"
    And the download of "<file>" fails partway
    When I run the installer
    Then the installer fails
    And what was installed is unchanged

    Examples:
      | file                          |
      | shampoo-linux-x86_64          |
      | skills/shampoo-init/SKILL.md  |
      | skills/shampoo-start/SKILL.md |
