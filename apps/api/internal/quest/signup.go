// Package quest owns quest reads and commands behind the product GraphQL API.
package quest

// placeQuestSignup is the participant status a signup writes. Open seats and
// signup type do not matter: the signup itself never takes a seat. The one
// exception follows the write: a Last Game Played live window (live_reshuffle.go).
func placeQuestSignup() string { return "waitlisted" }
