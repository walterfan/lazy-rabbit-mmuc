Feature: Host kickoff
  The room owner may remove an occupant; non-owners cannot.

  Scenario: Host kicks a participant who is notified and leaves
    Given a running chat server
    And "alice" has joined room "123456"
    And "bob" has joined room "123456"
    When "alice" kicks "bob"
    Then "bob" receives a kicked notice
    And "alice" receives a presence "left" for "bob"

  Scenario: A non-owner cannot kick
    Given a running chat server
    And "alice" has joined room "123456"
    And "bob" has joined room "123456"
    When "bob" kicks "alice"
    Then the kick from "bob" is rejected with code "forbidden"
