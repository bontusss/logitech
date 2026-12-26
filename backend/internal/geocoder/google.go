package geocoder

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const googlePlacesBaseURL = "https://places.googleapis.com"

// GoogleAdapter implements Places API (New) behind a disabled flag. At launch
// the flag is false, reverse geocoding is always disabled, and no request is
// made. The adapter stays compiled and fixture-tested for a later launch.
type GoogleAdapter struct {
	apiKey  string
	enabled bool
	baseURL string
	timeout time.Duration
	doer    HTTPDoer
}

func NewGoogle(apiKey string, enabled bool, baseURL string, timeout time.Duration, doer HTTPDoer) *GoogleAdapter {
	if baseURL == "" {
		baseURL = googlePlacesBaseURL
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if doer == nil {
		doer = &http.Client{}
	}
	return &GoogleAdapter{apiKey: strings.TrimSpace(apiKey), enabled: enabled, baseURL: strings.TrimRight(baseURL, "/"), timeout: timeout, doer: doer}
}

func (g *GoogleAdapter) Name() string { return ProviderGoogle }

func (g *GoogleAdapter) available() error {
	if !g.enabled || g.apiKey == "" {
		return ErrProviderDisabled
	}
	return nil
}

type googleText struct {
	Text string `json:"text"`
}

type googlePrediction struct {
	PlaceID          string     `json:"placeId"`
	Text             googleText `json:"text"`
	StructuredFormat *struct {
		MainText      googleText `json:"mainText"`
		SecondaryText googleText `json:"secondaryText"`
	} `json:"structuredFormat"`
}

type googleAutocompleteResponse struct {
	Suggestions []struct {
		PlacePrediction *googlePrediction `json:"placePrediction"`
	} `json:"suggestions"`
}

func (g *GoogleAdapter) Autocomplete(ctx context.Context, query string, session Session, bias Bias) ([]Suggestion, error) {
	if err := g.available(); err != nil {
		return nil, err
	}
	body := map[string]any{
		"input":               query,
		"sessionToken":        session.ProviderSessionToken,
		"includedRegionCodes": []string{"ng"},
		"languageCode":        "en",
	}
	if bias.Valid {
		body["locationBias"] = map[string]any{
			"rectangle": map[string]any{
				"low":  map[string]any{"latitude": bias.MinLat, "longitude": bias.MinLng},
				"high": map[string]any{"latitude": bias.MaxLat, "longitude": bias.MaxLng},
			},
		}
	}
	encoded, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, g.baseURL+"/v1/places:autocomplete", bytes.NewReader(encoded))
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.apiKey)
	req.Header.Set("X-Goog-FieldMask", "suggestions.placePrediction.placeId,suggestions.placePrediction.text,suggestions.placePrediction.structuredFormat")
	respBody, _, err := requestJSON(ctx, g.doer, req, g.timeout)
	if err != nil {
		return nil, err
	}
	var payload googleAutocompleteResponse
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return nil, ErrProviderUnavailable
	}
	suggestions := make([]Suggestion, 0, len(payload.Suggestions))
	for _, item := range payload.Suggestions {
		prediction := item.PlacePrediction
		if prediction == nil || prediction.PlaceID == "" {
			continue
		}
		primary := strings.TrimSpace(prediction.Text.Text)
		secondary := ""
		if prediction.StructuredFormat != nil {
			if text := strings.TrimSpace(prediction.StructuredFormat.MainText.Text); text != "" {
				primary = text
			}
			secondary = strings.TrimSpace(prediction.StructuredFormat.SecondaryText.Text)
		}
		if primary == "" {
			continue
		}
		suggestions = append(suggestions, Suggestion{
			SuggestionID:  prediction.PlaceID,
			PrimaryText:   primary,
			SecondaryText: secondary,
		})
	}
	return suggestions, nil
}

type googlePlaceResponse struct {
	ID               string `json:"id"`
	FormattedAddress string `json:"formattedAddress"`
	DisplayName      struct {
		Text string `json:"text"`
	} `json:"displayName"`
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	AddressComponents []struct {
		LongText  string   `json:"longText"`
		ShortText string   `json:"shortText"`
		Types     []string `json:"types"`
	} `json:"addressComponents"`
}

func (g *GoogleAdapter) Details(ctx context.Context, suggestionID string, session Session) (Place, error) {
	if err := g.available(); err != nil {
		return Place{}, err
	}
	requestURL := g.baseURL + "/v1/places/" + url.PathEscape(suggestionID)
	if session.ProviderSessionToken != "" {
		requestURL += "?sessionToken=" + url.QueryEscape(session.ProviderSessionToken)
	}
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return Place{}, ErrProviderUnavailable
	}
	req.Header.Set("X-Goog-Api-Key", g.apiKey)
	req.Header.Set("X-Goog-FieldMask", "id,formattedAddress,location,addressComponents,displayName")
	respBody, _, err := requestJSON(ctx, g.doer, req, g.timeout)
	if err != nil {
		return Place{}, err
	}
	var payload googlePlaceResponse
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return Place{}, ErrProviderUnavailable
	}
	if payload.ID == "" {
		payload.ID = suggestionID
	}
	place := Place{
		Provider:         ProviderGoogle,
		ProviderPlaceID:  payload.ID,
		FormattedAddress: strings.TrimSpace(payload.FormattedAddress),
		Latitude:         payload.Location.Latitude,
		Longitude:        payload.Location.Longitude,
		Name:             strings.TrimSpace(payload.DisplayName.Text),
	}
	for _, component := range payload.AddressComponents {
		value := strings.TrimSpace(component.LongText)
		if value == "" {
			value = strings.TrimSpace(component.ShortText)
		}
		for _, componentType := range component.Types {
			switch componentType {
			case "country":
				place.Components.CountryCode = strings.ToLower(strings.TrimSpace(component.ShortText))
			case "administrative_area_level_1":
				place.Components.State = value
			case "administrative_area_level_2":
				place.Components.LGA = value
			case "locality":
				place.Components.Locality = value
			case "sublocality_level_1", "neighborhood":
				if place.Components.Neighbourhood == "" {
					place.Components.Neighbourhood = value
				}
			case "postal_code":
				place.Components.PostalCode = value
			}
		}
	}
	if place.FormattedAddress == "" && place.Name == "" {
		return Place{}, ErrNoSuggestions
	}
	return place, nil
}

func (g *GoogleAdapter) Reverse(context.Context, float64, float64) (Place, error) {
	return Place{}, ErrReverseDisabled
}

func (g *GoogleAdapter) Health(ctx context.Context) Health {
	start := time.Now()
	health := Health{Status: "ok", CheckedAt: time.Now().UTC()}
	if err := g.available(); err != nil {
		health.Status = "degraded"
		health.Reason = "google provider is disabled"
		return health
	}
	suggestions, err := g.Autocomplete(ctx, "Ariaria Market, Aba", Session{ProviderSessionToken: "health"}, Bias{})
	health.LatencyMS = int(time.Since(start).Milliseconds())
	if err != nil {
		health.Status = "degraded"
		health.Reason = err.Error()
	} else if len(suggestions) == 0 {
		health.Status = "degraded"
		health.Reason = ErrNoSuggestions.Error()
	}
	return health
}
