package model

import "time"

type GenerateRequest struct {
	Destination string   `json:"destination"`
	Days        int      `json:"days"`
	Interests   []string `json:"interests"`
}

type Place struct {
	ID        string  `json:"id" dynamodbav:"id"`
	Name      string  `json:"name" dynamodbav:"name"`
	Address   string  `json:"address" dynamodbav:"address"`
	Category  string  `json:"category" dynamodbav:"category"`
	Rating    float64 `json:"rating,omitempty" dynamodbav:"rating,omitempty"`
	Latitude  float64 `json:"latitude,omitempty" dynamodbav:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty" dynamodbav:"longitude,omitempty"`
}

type Stop struct {
	StartTime string `json:"startTime" dynamodbav:"startTime"`
	EndTime   string `json:"endTime" dynamodbav:"endTime"`
	Place     Place  `json:"place" dynamodbav:"place"`
	Notes     string `json:"notes" dynamodbav:"notes"`
}

type DayPlan struct {
	Day   int    `json:"day" dynamodbav:"day"`
	Title string `json:"title" dynamodbav:"title"`
	Stops []Stop `json:"stops" dynamodbav:"stops"`
}

type Itinerary struct {
	ID          string    `json:"id" dynamodbav:"id"`
	Destination string    `json:"destination" dynamodbav:"destination"`
	Days        int       `json:"days" dynamodbav:"days"`
	Interests   []string  `json:"interests" dynamodbav:"interests"`
	Plans       []DayPlan `json:"plans" dynamodbav:"plans"`
	CreatedAt   time.Time `json:"createdAt" dynamodbav:"createdAt"`
}
