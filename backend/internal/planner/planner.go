package planner

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/pavankumaretta/trip-planner/backend/internal/model"
)

func Build(req model.GenerateRequest, places []model.Place) model.Itinerary {
	slots := []struct {
		start string
		end   string
		note  string
	}{
		{"09:00", "11:00", "Start early and allow time for transit."},
		{"11:30", "13:00", "Explore nearby highlights before lunch."},
		{"14:00", "16:00", "Reserve this block for the main afternoon activity."},
		{"17:00", "19:00", "Finish with a relaxed evening stop."},
	}

	plans := make([]model.DayPlan, req.Days)
	cursor := 0
	for day := 1; day <= req.Days; day++ {
		dayStops := make([]model.Stop, 0, len(slots))
		for _, slot := range slots {
			if len(places) == 0 {
				break
			}
			place := places[cursor%len(places)]
			cursor++
			dayStops = append(dayStops, model.Stop{
				StartTime: slot.start,
				EndTime:   slot.end,
				Place:     place,
				Notes:     slot.note,
			})
		}
		plans[day-1] = model.DayPlan{
			Day:   day,
			Title: fmt.Sprintf("Day %d · %s", day, strings.Title(req.Destination)),
			Stops: dayStops,
		}
	}

	return model.Itinerary{
		ID:          newID(),
		Destination: req.Destination,
		Days:        req.Days,
		Interests:   req.Interests,
		Plans:       plans,
		CreatedAt:   time.Now().UTC(),
	}
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("trip-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
