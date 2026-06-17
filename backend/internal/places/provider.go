package places

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pavankumaretta/trip-planner/backend/internal/model"
)

type Provider interface {
	Search(ctx context.Context, destination string, interests []string, limit int) ([]model.Place, error)
}

func New(apiKey string) Provider {
	if strings.TrimSpace(apiKey) == "" {
		return demoProvider{}
	}
	return &googleProvider{
		apiKey: apiKey,
		client: &http.Client{Timeout: 12 * time.Second},
	}
}

type googleProvider struct {
	apiKey string
	client *http.Client
}

type googleSearchRequest struct {
	TextQuery      string `json:"textQuery"`
	MaxResultCount int    `json:"maxResultCount"`
}

type googleSearchResponse struct {
	Places []struct {
		ID          string `json:"id"`
		DisplayName struct {
			Text string `json:"text"`
		} `json:"displayName"`
		FormattedAddress string  `json:"formattedAddress"`
		Rating           float64 `json:"rating"`
		Location         struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
		PrimaryTypeDisplayName struct {
			Text string `json:"text"`
		} `json:"primaryTypeDisplayName"`
	} `json:"places"`
}

func (p *googleProvider) Search(ctx context.Context, destination string, interests []string, limit int) ([]model.Place, error) {
	query := strings.TrimSpace(strings.Join(interests, " ") + " attractions in " + destination)
	body, _ := json.Marshal(googleSearchRequest{TextQuery: query, MaxResultCount: limit})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://places.googleapis.com/v1/places:searchText", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", p.apiKey)
	req.Header.Set("X-Goog-FieldMask", "places.id,places.displayName,places.formattedAddress,places.rating,places.location,places.primaryTypeDisplayName")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("google places returned %s", resp.Status)
	}

	var payload googleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]model.Place, 0, len(payload.Places))
	for _, item := range payload.Places {
		result = append(result, model.Place{
			ID:        item.ID,
			Name:      item.DisplayName.Text,
			Address:   item.FormattedAddress,
			Category:  item.PrimaryTypeDisplayName.Text,
			Rating:    item.Rating,
			Latitude:  item.Location.Latitude,
			Longitude: item.Location.Longitude,
		})
	}
	return result, nil
}

type demoProvider struct{}

func (demoProvider) Search(_ context.Context, destination string, interests []string, limit int) ([]model.Place, error) {
	categories := []string{"Landmark", "Museum", "Local Food", "Park", "Historic Site", "Viewpoint", "Market", "Neighborhood"}
	if len(interests) > 0 {
		categories = append(interests, categories...)
	}
	if limit < 1 {
		limit = 8
	}
	result := make([]model.Place, 0, limit)
	slug := url.QueryEscape(strings.ToLower(destination))
	for i := 0; i < limit; i++ {
		category := title(categories[i%len(categories)])
		name := fmt.Sprintf("%s %s %d", destination, category, i+1)
		sum := sha1.Sum([]byte(slug + name))
		result = append(result, model.Place{
			ID:       hex.EncodeToString(sum[:8]),
			Name:     name,
			Address:  fmt.Sprintf("Central %s", destination),
			Category: category,
			Rating:   4.0 + float64(i%9)/10,
		})
	}
	return result, nil
}

func title(s string) string {
	words := strings.Fields(strings.TrimSpace(s))
	for i, word := range words {
		if word == "" {
			continue
		}
		words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}
	return strings.Join(words, " ")
}
