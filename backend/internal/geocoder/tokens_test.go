package geocoder

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/geo"
)

func TestTokensAreSignedAndTamperProof(t *testing.T) {
	signer := NewSigner("test-secret-at-least-32-characters-long")
	token, err := signer.signSuggestion(ProviderGeoapify, "place-1", "session-1", time.Now().Add(time.Minute))
	require.NoError(t, err)
	claims, err := signer.verifySuggestion(token)
	require.NoError(t, err)
	require.Equal(t, ProviderGeoapify, claims.Provider)
	require.Equal(t, "place-1", claims.PlaceID)
	require.Equal(t, "session-1", claims.SessionID)

	tampered := token[:len(token)-1] + "x"
	_, err = signer.verifySuggestion(tampered)
	require.ErrorIs(t, err, ErrInvalidToken)

	expired, err := signer.signSuggestion(ProviderGeoapify, "place-1", "session-1", time.Now().Add(-time.Minute))
	require.NoError(t, err)
	_, err = signer.verifySuggestion(expired)
	require.ErrorIs(t, err, ErrInvalidToken)
}

func TestLocationTokenCarriesBOLResult(t *testing.T) {
	signer := NewSigner("test-secret-at-least-32-characters-long")
	lgaID := uuid.New()
	result := geo.Result{
		LgaID: &lgaID, ResolvedZoneIDs: []uuid.UUID{lgaID}, Status: geo.StatusResolved,
		Confidence: 0.95, Method: "lga_polygon",
	}
	token, err := signer.signLocation(locationClaims{
		Provider: ProviderGeoapify, Side: "origin", SessionID: "session-1",
		Latitude: 5.1, Longitude: 7.3, Result: result, ExpiresAt: time.Now().Add(time.Minute),
	})
	require.NoError(t, err)
	claims, err := signer.verifyLocation(token)
	require.NoError(t, err)
	require.Equal(t, "origin", claims.Side)
	require.Equal(t, result.Status, claims.Result.Status)
	require.Equal(t, []uuid.UUID{lgaID}, claims.Result.ResolvedZoneIDs)
}

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestGeoapifyAutocompleteDetailsAndReverse(t *testing.T) {
	var requests []*http.Request
	adapter := NewGeoapify("server-key", "https://geo.example", time.Second, doerFunc(func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req)
		switch req.URL.Path {
		case "/v1/geocode/autocomplete":
			return response(200, `{"results":[
				{"place_id":"p1","address_line1":"Ariaria Market","address_line2":"Aba, Abia, Nigeria","formatted":"Ariaria Market, Aba, Abia, Nigeria","lat":5.106,"lon":7.366,"city":"Aba","county":"Aba North","state":"Abia","country_code":"ng","name":"Ariaria Market"},
				{"place_id":"p2","address_line1":"Times Square","formatted":"Times Square, New York","lat":40.7,"lon":-74.0,"country_code":"us"}
			]}`), nil
		case "/v1/geocode/search":
			return response(200, `{"results":[{"place_id":"p1","address_line1":"Ariaria Market","formatted":"Ariaria Market, Aba, Abia, Nigeria","lat":5.106,"lon":7.366,"city":"Aba","county":"Aba North","state":"Abia","country_code":"ng"}]}`), nil
		case "/v1/geocode/reverse":
			return response(200, `{"results":[{"place_id":"r1","formatted":"Ariaria, Aba, Abia, Nigeria","lat":5.1,"lon":7.3,"city":"Aba","state":"Abia","country_code":"ng"}]}`), nil
		default:
			return response(404, `{}`), nil
		}
	}))
	bias := Bias{Valid: true, MinLat: 4.5, MinLng: 7, MaxLat: 6, MaxLng: 8}
	suggestions, err := adapter.Autocomplete(context.Background(), "Ariaria", Session{ProviderSessionToken: "s"}, bias)
	require.NoError(t, err)
	require.Len(t, suggestions, 1, "non-NG results must be filtered")
	require.Equal(t, "Ariaria Market", suggestions[0].PrimaryText)
	require.NotNil(t, suggestions[0].Place)
	require.Equal(t, "Aba North", suggestions[0].Place.Components.LGA)
	query := requests[0].URL.Query()
	require.Equal(t, "countrycode:ng", query.Get("filter"))
	require.Equal(t, "5", query.Get("limit"))
	require.Equal(t, "server-key", query.Get("apiKey"))
	require.Contains(t, query.Get("bias"), "rect:")

	place, err := adapter.Details(context.Background(), "p1", Session{})
	require.NoError(t, err)
	require.Equal(t, "p1", place.ProviderPlaceID)
	require.Equal(t, "Aba North", place.Components.LGA)
	require.Equal(t, "p1", requests[1].URL.Query().Get("id"))

	reversed, err := adapter.Reverse(context.Background(), 5.1, 7.3)
	require.NoError(t, err)
	require.Equal(t, "Ariaria, Aba, Abia, Nigeria", reversed.FormattedAddress)
	require.Equal(t, "5.1", requests[2].URL.Query().Get("lat"))
	require.Equal(t, "7.3", requests[2].URL.Query().Get("lon"))
}

func TestGeoapifyErrorMapping(t *testing.T) {
	limited := NewGeoapify("key", "https://geo.example", time.Second, doerFunc(func(*http.Request) (*http.Response, error) {
		return response(429, `{}`), nil
	}))
	_, err := limited.Autocomplete(context.Background(), "Aba", Session{}, Bias{})
	require.ErrorIs(t, err, ErrRateLimited)

	timedOut := NewGeoapify("key", "https://geo.example", time.Second, doerFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	}))
	_, err = timedOut.Autocomplete(context.Background(), "Aba", Session{}, Bias{})
	require.ErrorIs(t, err, ErrProviderTimeout)
}

func TestGoogleDisabledAtLaunch(t *testing.T) {
	called := false
	adapter := NewGoogle("key", false, "https://places.example", time.Second, doerFunc(func(*http.Request) (*http.Response, error) {
		called = true
		return response(200, `{}`), nil
	}))
	_, err := adapter.Autocomplete(context.Background(), "Ariaria", Session{}, Bias{})
	require.ErrorIs(t, err, ErrProviderDisabled)
	_, err = adapter.Details(context.Background(), "p1", Session{})
	require.ErrorIs(t, err, ErrProviderDisabled)
	_, err = adapter.Reverse(context.Background(), 5.1, 7.3)
	require.ErrorIs(t, err, ErrReverseDisabled)
	require.False(t, called, "disabled adapter must not make network calls")
	require.Equal(t, "degraded", adapter.Health(context.Background()).Status)
}

func TestGoogleEnabledFixtureContract(t *testing.T) {
	var autocompleteReq *http.Request
	var detailsReq *http.Request
	adapter := NewGoogle("google-key", true, "https://places.example", time.Second, doerFunc(func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, ":autocomplete") {
			autocompleteReq = req
			return response(200, `{"suggestions":[{"placePrediction":{"placeId":"gp1","text":{"text":"Ariaria Market, Aba"},"structuredFormat":{"mainText":{"text":"Ariaria Market"},"secondaryText":{"text":"Aba, Abia"}}}}]}`), nil
		}
		detailsReq = req
		return response(200, `{"id":"gp1","formattedAddress":"Ariaria Market, Aba, Nigeria","displayName":{"text":"Ariaria Market"},"location":{"latitude":5.106,"longitude":7.366},"addressComponents":[
			{"longText":"Nigeria","shortText":"NG","types":["country"]},
			{"longText":"Abia","shortText":"AB","types":["administrative_area_level_1"]},
			{"longText":"Aba North","shortText":"Aba North","types":["administrative_area_level_2"]},
			{"longText":"Aba","shortText":"Aba","types":["locality"]},
			{"longText":"Ariaria","shortText":"Ariaria","types":["sublocality_level_1"]},
			{"longText":"450001","shortText":"450001","types":["postal_code"]}
		]}`), nil
	}))
	suggestions, err := adapter.Autocomplete(context.Background(), "Ariaria", Session{ProviderSessionToken: "sess-1"}, Bias{Valid: true, MinLat: 5, MinLng: 7, MaxLat: 6, MaxLng: 8})
	require.NoError(t, err)
	require.Len(t, suggestions, 1)
	require.Equal(t, "gp1", suggestions[0].SuggestionID)
	require.Equal(t, "Ariaria Market", suggestions[0].PrimaryText)
	require.Equal(t, "Aba, Abia", suggestions[0].SecondaryText)
	require.NotNil(t, autocompleteReq)
	require.Equal(t, "google-key", autocompleteReq.Header.Get("X-Goog-Api-Key"))
	require.Contains(t, autocompleteReq.Header.Get("X-Goog-FieldMask"), "placePrediction.placeId")
	var body map[string]any
	require.NoError(t, json.NewDecoder(autocompleteReq.Body).Decode(&body))
	require.Equal(t, "Ariaria", body["input"])
	require.Equal(t, "sess-1", body["sessionToken"])
	require.Equal(t, []any{"ng"}, body["includedRegionCodes"])
	require.NotNil(t, body["locationBias"])

	place, err := adapter.Details(context.Background(), "gp1", Session{ProviderSessionToken: "sess-1"})
	require.NoError(t, err)
	require.NotNil(t, detailsReq)
	require.Equal(t, "/v1/places/gp1", detailsReq.URL.Path)
	require.Equal(t, "sess-1", detailsReq.URL.Query().Get("sessionToken"))
	require.Equal(t, "id,formattedAddress,location,addressComponents,displayName", detailsReq.Header.Get("X-Goog-FieldMask"))
	require.Equal(t, "ng", place.Components.CountryCode)
	require.Equal(t, "Abia", place.Components.State)
	require.Equal(t, "Aba North", place.Components.LGA)
	require.Equal(t, "Aba", place.Components.Locality)
	require.Equal(t, "Ariaria", place.Components.Neighbourhood)
	require.Equal(t, "450001", place.Components.PostalCode)
}

func TestGuardDailyCapAndRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	guard := NewGuard(ProviderGeoapify, 2, 5, nil, func() time.Time { return now })
	require.NoError(t, guard.Consume(context.Background()))
	require.NoError(t, guard.Consume(context.Background()))
	require.ErrorIs(t, guard.Consume(context.Background()), ErrCapReached)
	requests, _, _, capHits := guard.Usage()
	require.Equal(t, 2, requests)
	require.Equal(t, 1, capHits)

	now = now.Add(24 * time.Hour)
	require.NoError(t, guard.Consume(context.Background()), "new UTC day resets the local counter")

	rateGuard := NewGuard(ProviderGeoapify, 0, 1, nil, func() time.Time { return now })
	require.NoError(t, rateGuard.Consume(context.Background()))
	require.ErrorIs(t, rateGuard.Consume(context.Background()), ErrRateLimited)
	now = now.Add(time.Second)
	require.NoError(t, rateGuard.Consume(context.Background()))
}

var _ = errors.Is
