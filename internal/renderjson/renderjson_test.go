package renderjson

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lthummus/seattle-sports-today/internal/events"
)

func TestRenderJSON(t *testing.T) {
	seattleToday := time.Date(2026, time.December, 10, 0, 0, 0, 0, events.SeattleTimeZone)

	results := &events.EventResults{
		TodayEvent: []*events.Event{
			{
				ID:        "kraken-1",
				TeamName:  "Seattle Kraken",
				Opponent:  "Washington Capitals",
				Venue:     "Climate Pledge Arena",
				LocalTime: "6:30 PM",
				RawTime:   1796956200,
			},
			{
				ID:             "concert-1",
				EventName:      "Christmas with CeCe Winans",
				Venue:          "WAMU Theater",
				LocalTime:      "7:00 PM",
				RawDescription: "Christmas with CeCe Winans is at WAMU Theater. It starts at 7:00 PM",
				RawTime:        1796958000,
			},
		},
		TomorrowEvents: []*events.Event{
			{
				ID:             "comedy-1",
				EventName:      "Jo Koy: Just Being Koy Tour",
				Venue:          "Climate Pledge Arena",
				LocalTime:      "8:00 PM",
				RawDescription: "Jo Koy: Just Being Koy Tour is at Climate Pledge Arena. It starts at 8:00 PM",
				RawTime:        1797048000,
			},
		},
	}

	raw, err := RenderJSON(results, seattleToday)
	require.NoError(t, err)

	var decoded struct {
		Date           string           `json:"date"`
		Events         []map[string]any `json:"events"`
		TomorrowEvents []map[string]any `json:"tomorrow_events"`
	}
	require.NoError(t, json.Unmarshal(raw, &decoded))

	assert.Equal(t, "2026-12-10", decoded.Date)
	require.Len(t, decoded.Events, 2)

	sportsEvent := decoded.Events[0]
	assert.Equal(t, "Seattle Kraken are playing against the Washington Capitals at Climate Pledge Arena. The game starts at 6:30 PM.", sportsEvent["description"])
	assert.Equal(t, "Seattle Kraken", sportsEvent["team_name"])
	assert.Equal(t, "Washington Capitals", sportsEvent["opponent"])
	assert.Equal(t, "Climate Pledge Arena", sportsEvent["venue"])
	assert.Equal(t, "6:30 PM", sportsEvent["local_time"])
	assert.Equal(t, float64(1796956200), sportsEvent["unix_time"])
	assert.NotContains(t, sportsEvent, "event_name")

	concertEvent := decoded.Events[1]
	assert.Equal(t, "Christmas with CeCe Winans is at WAMU Theater. It starts at 7:00 PM", concertEvent["description"])
	assert.Equal(t, "Christmas with CeCe Winans", concertEvent["event_name"])
	assert.Equal(t, "WAMU Theater", concertEvent["venue"])
	assert.Equal(t, "7:00 PM", concertEvent["local_time"])
	assert.Equal(t, float64(1796958000), concertEvent["unix_time"])
	assert.NotContains(t, concertEvent, "team_name")
	assert.NotContains(t, concertEvent, "opponent")

	require.Len(t, decoded.TomorrowEvents, 1)
	tomorrowEvent := decoded.TomorrowEvents[0]
	assert.Equal(t, "Jo Koy: Just Being Koy Tour", tomorrowEvent["event_name"])
	assert.Equal(t, "Climate Pledge Arena", tomorrowEvent["venue"])
	assert.Equal(t, "8:00 PM", tomorrowEvent["local_time"])
	assert.Equal(t, float64(1797048000), tomorrowEvent["unix_time"])
	assert.NotContains(t, tomorrowEvent, "team_name")
	assert.NotContains(t, tomorrowEvent, "opponent")
}
