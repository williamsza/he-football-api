package domain

import "time"

type Match struct {
	ID         string    `json:"id"`
	HomeClubID string    `json:"home_club_id"`
	AwayClubID string    `json:"away_club_id"`
	Result     string    `json:"result"`
	StadiumID  string    `json:"stadium_id"`
	DateTime   time.Time `json:"date_time"`
}

func (m *Match) IsMatchCompleted() bool {
	return m.Result != ""
}

func (m *Match) ScheduleMatch(dateTime time.Time) {
	m.DateTime = dateTime
}