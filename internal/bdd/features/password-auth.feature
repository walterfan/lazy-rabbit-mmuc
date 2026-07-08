Feature: Optional room password set by host
  The first occupant may set a room password; joiners must supply it.

  Scenario: Correct password admits the joiner
    Given a running chat server
    And "alice" has created room "123456" with password "secret"
    When a user joins room "123456" with name "bob" and password "secret"
    Then the join succeeds

  Scenario: Wrong password is rejected and connection stays open
    Given a running chat server
    And "alice" has created room "123456" with password "secret"
    When a user joins room "123456" with name "bob" and password "wrong1"
    Then the join is rejected with code "unauthorized"

  Scenario: Missing password is rejected
    Given a running chat server
    And "alice" has created room "123456" with password "secret"
    When a user joins room "123456" with name "carol" and no password
    Then the join is rejected with code "unauthorized"
