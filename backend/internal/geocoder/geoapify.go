package geocoder

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const geoapifyBaseURL = "https://api.geoapify.com"

// GeoapifyAdapter ports the existing browser request shape and field mapping
// to Go. The map key stays for tiles; this adapter uses the server key.
type GeoapifyAdapter struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	doer    HTTPDoer
}

func NewGeoapify(apiKey, baseURL string, timeout time.Duration, doer HTTPDoer) *GeoapifyAdapter {
	if baseURL == "" {
		baseURL = geoapifyBaseURL
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if doer == nil {
		doer = &http.Client{}
	}
	return &GeoapifyAdapter{apiKey: strings.TrimSpace(apiKey), baseURL: strings.TrimRight(baseURL, "/"), timeout: timeout, doer: doer}
}

func (g *GeoapifyAdapter) Name() string { return ProviderGeoapify }

type geoapifyResult struct {
	PlaceID       string   `json:"place_id"`
	Formatted     string   `json:"formatted"`
	AddressLine1  string   `json:"address_line1"`
	AddressLine2  string   `json:"address_line2"`
	Name          string   `json:"name"`
	City          string   `json:"city"`
	County        string   `json:"county"`
	District      string   `json:"district"`
	Suburb        string   `json:"suburb"`
	Neighbourhood string   `json:"neighbourhood"`
	State         string   `json:"state"`
	Postcode      string   `json:"postcode"`
	CountryCode   string   `json:"country_code"`
	Lat           *float64 `json:"lat"`
	Lon           *float64 `json:"lon"`
}

type geoapifyResponse struct {
	Results []geoapifyResult `json:"results"`
}

func (g *GeoapifyAdapter) placeFromResult(result geoapifyResult) (Place, bool) {
	if result.Lat == nil || result.Lon == nil {
		return Place{}, false
	}
	formatted := strings.TrimSpace(result.Formatted)
	if formatted == "" {
		formatted = strings.TrimSpace(strings.Join(nonEmpty(result.AddressLine1, result.AddressLine2), ", "))
	}
	if formatted == "" {
		formatted = strings.TrimSpace(result.Name)
	}
	if formatted == "" {
		return Place{}, false
	}
	lga := result.County
	if lga == "" {
		lga = result.District
	}
	neighbourhood := result.Suburb
	if neighbourhood == "" {
		neighbourhood = result.Neighbourhood
	}
	return Place{
		Provider:         ProviderGeoapify,
		ProviderPlaceID:  result.PlaceID,
		FormattedAddress: formatted,
		Latitude:         *result.Lat,
		Longitude:        *result.Lon,
		Name:             strings.TrimSpace(result.Name),
		Components: AddressComponents{
			CountryCode:   strings.ToLower(strings.TrimSpace(result.CountryCode)),
			State:         strings.TrimSpace(result.State),
			LGA:           strings.TrimSpace(lga),
			Locality:      strings.TrimSpace(result.City),
			Neighbourhood: strings.TrimSpace(neighbourhood),
			PostalCode:    strings.TrimSpace(result.Postcode),
		},
	}, true
}

func (g *GeoapifyAdapter) do(ctx context.Context, path string, params url.Values) ([]byte, error) {
	if g.apiKey == "" {
		return nil, ErrProviderUnavailable
	}
	params.Set("apiKey", g.apiKey)
	params.Set("format", "json")
	params.Set("lang", "en")
	requestURL := g.baseURL + path + "?" + params.Encode()
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	body, _, err := requestJSON(ctx, g.doer, req, g.timeout)
	return body, err
}

func (g *GeoapifyAdapter) Autocomplete(ctx context.Context, query string, session Session, bias Bias) ([]Suggestion, error) {
	params := url.Values{}
	params.Set("text", query)
	params.Set("filter", "countrycode:ng")
	params.Set("limit", "5")
	if bias.Valid {
		params.Set("bias", fmt.Sprintf("rect:%.5f,%.5f,%.5f,%.5f", bias.MinLng, bias.MinLat, bias.MaxLng, bias.MaxLat))
	}
	body, err := g.do(ctx, "/v1/geocode/autocomplete", params)
	if err != nil {
		return nil, err
	}
	var payload geoapifyResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, ErrProviderUnavailable
	}
	suggestions := make([]Suggestion, 0, len(payload.Results))
	for _, result := range payload.Results {
		place, ok := g.placeFromResult(result)
		if !ok {
			continue
		}
		if place.Components.CountryCode != "" && place.Components.CountryCode != "ng" {
			continue
		}
		primary := strings.TrimSpace(result.AddressLine1)
		if primary == "" {
			primary = place.Name
		}
		if primary == "" {
			primary = place.FormattedAddress
		}
		secondary := strings.TrimSpace(result.AddressLine2)
		if secondary == "" && place.FormattedAddress != primary {
			secondary = strings.TrimPrefix(strings.TrimPrefix(place.FormattedAddress, primary), ",")
			secondary = strings.TrimSpace(secondary)
		}
		if secondary == "" {
			secondary = strings.TrimSpace(strings.Join(nonEmpty(place.Components.Locality, place.Components.State), ", "))
		}
		placeCopy := place
		suggestions = append(suggestions, Suggestion{
			SuggestionID:  place.ProviderPlaceID,
			PrimaryText:   primary,
			SecondaryText: secondary,
			Place:         &placeCopy,
		})
	}
	return suggestions, nil
}

func (g *GeoapifyAdapter) Details(ctx context.Context, suggestionID string, _ Session) (Place, error) {
	params := url.Values{}
	params.Set("id", suggestionID)
	body, err := g.do(ctx, "/v1/geocode/search", params)
	if err != nil {
		return Place{}, err
	}
	var payload geoapifyResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return Place{}, ErrProviderUnavailable
	}
	if len(payload.Results) == 0 {
		return Place{}, ErrNoSuggestions
	}
	place, ok := g.placeFromResult(payload.Results[0])
	if !ok {
		return Place{}, ErrNoSuggestions
	}
	if place.ProviderPlaceID == "" {
		place.ProviderPlaceID = suggestionID
	}
	return place, nil
}

func (g *GeoapifyAdapter) Reverse(ctx context.Context, lat, lng float64) (Place, error) {
	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
	params.Set("lon", strconv.FormatFloat(lng, 'f', -1, 64))
	body, err := g.do(ctx, "/v1/geocode/reverse", params)
	if err != nil {
		return Place{}, err
	}
	var payload geoapifyResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return Place{}, ErrProviderUnavailable
	}
	if len(payload.Results) == 0 {
		return Place{}, ErrNoSuggestions
	}
	place, ok := g.placeFromResult(payload.Results[0])
	if !ok {
		return Place{}, ErrNoSuggestions
	}
	return place, nil
}

func (g *GeoapifyAdapter) Health(ctx context.Context) Health {
	start := time.Now()
	params := url.Values{}
	params.Set("text", "Ariaria Market, Aba")
	params.Set("filter", "countrycode:ng")
	params.Set("limit", "1")
	_, err := g.do(ctx, "/v1/geocode/autocomplete", params)
	health := Health{Status: "ok", CheckedAt: time.Now().UTC(), LatencyMS: int(time.Since(start).Milliseconds())}
	if err != nil {
		health.Status = "degraded"
		health.Reason = err.Error()
	}
	return health
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
