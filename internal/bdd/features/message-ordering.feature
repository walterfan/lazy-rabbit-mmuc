Feature: Consistent message ordering
  All occupants observe the same relative ordering of messages.

  Scenario: Two occupants see identical ordering
    Given a running chat server
    And "alice" has joined room "123456"
    And "bob" has joined room "123456"
    When "alice" sends "m1"
    And "bob" sends "m2"
    Then both occupants see "m1" before "m2"
