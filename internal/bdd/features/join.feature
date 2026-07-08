Feature: Join a room by number with a unique name
  As a user I join a room by its number with a name that must be unique per room.

  Scenario: Duplicate name in the same room is rejected
    Given a running chat server
    And "alice" has joined room "123456"
    When a user tries to join room "123456" with name "alice"
    Then the join is rejected with code "name_taken"

  Scenario: Presence is broadcast when an occupant leaves
    Given a running chat server
    And "alice" has joined room "123456"
    And "bob" has joined room "123456"
    When "bob" leaves the room
    Then "alice" receives a presence "left" for "bob"
