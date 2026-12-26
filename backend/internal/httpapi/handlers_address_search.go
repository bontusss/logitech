package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/geocoder"
)

func decodeStrictJSON(c *gin.Context, destination any) error {
	if c.Request.Body == nil {
		return geocoder.ErrInvalidInput
	}
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return geocoder.ErrInvalidInput
	}
	return nil
}

func (a *API) addressCustomerID(c *gin.Context) *string {
	user, ok := currentUser(c)
	if !ok {
		return nil
	}
	id := user.ID.String()
	return &id
}

func (a *API) setAddressSessionCookie(c *gin.Context, token string) {
	if token == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "bol_address_session",
		Value:    token,
		Path:     "/",
		MaxAge:   int((30 * time.Minute).Seconds()),
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *API) failAddressSearch(c *gin.Context, err error) {
	switch {
	case errors.Is(err, geocoder.ErrInvalidInput):
		fail(c, http.StatusBadRequest, "invalid_address_input", "Enter at least 3 characters and choose an address.")
	case errors.Is(err, geocoder.ErrProviderMismatch):
		fail(c, http.StatusConflict, "provider_session_mismatch", "This address session belongs to another provider. Start a new search.")
	case errors.Is(err, geocoder.ErrProviderDisabled):
		fail(c, http.StatusUnprocessableEntity, "provider_disabled", "That address provider is not available.")
	case errors.Is(err, geocoder.ErrRateLimited):
		fail(c, http.StatusTooManyRequests, "provider_rate_limited", "Address lookup is busy. Drop a pin or enter the address manually.")
	case errors.Is(err, geocoder.ErrCapReached):
		fail(c, http.StatusTooManyRequests, "provider_cap_reached", "Address lookup has reached its daily limit. Drop a pin or enter the address manually.")
	case errors.Is(err, geocoder.ErrProviderTimeout):
		fail(c, http.StatusGatewayTimeout, "provider_timeout", "Address lookup timed out. Drop a pin or enter the address manually.")
	case errors.Is(err, geocoder.ErrProviderUnavailable):
		fail(c, http.StatusServiceUnavailable, "provider_unavailable", "Address lookup is unavailable right now. Drop a pin or enter the address manually.")
	case errors.Is(err, geocoder.ErrInvalidSession):
		fail(c, http.StatusUnauthorized, "invalid_address_session", "Your address session expired. Search for the address again.")
	case errors.Is(err, geocoder.ErrInvalidToken):
		fail(c, http.StatusBadRequest, "invalid_location_token", "That location has expired. Choose the address again.")
	case errors.Is(err, geocoder.ErrInvalidCandidate):
		fail(c, http.StatusUnprocessableEntity, "invalid_candidate", "Choose one of the suggested areas.")
	case errors.Is(err, geocoder.ErrLocationSide):
		fail(c, http.StatusUnprocessableEntity, "location_side_mismatch", "Use the origin token for origin and the destination token for destination.")
	case errors.Is(err, geocoder.ErrLocationNotReady):
		fail(c, http.StatusUnprocessableEntity, "location_not_ready", "Confirm or move the pin before searching.")
	case errors.Is(err, geocoder.ErrNotFound):
		fail(c, http.StatusNotFound, "location_not_found", "That area was not found.")
	default:
		a.handleServiceError(c, err)
	}
}

func (a *API) addressAutocomplete(c *gin.Context) {
	var req struct {
		Query        string `json:"query"`
		SessionToken string `json:"session_token"`
		Provider     string `json:"provider"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if req.SessionToken != "" && a.limiter != nil {
		if ok, _ := a.limiter.Allow(c.Request.Context(), "address-session:"+req.SessionToken+":autocomplete", 10, time.Minute); !ok {
			fail(c, http.StatusTooManyRequests, "rate_limited", "Too many address lookups. Wait a moment and try again.")
			return
		}
	}
	response, err := a.addressSearch.Autocomplete(c.Request.Context(), geocoder.AutocompleteRequest{
		Query: req.Query, SessionToken: req.SessionToken, Provider: req.Provider,
		CustomerID: a.addressCustomerID(c), IP: c.ClientIP(),
	})
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	a.setAddressSessionCookie(c, response.SessionToken)
	c.JSON(http.StatusOK, response)
}

func (a *API) addressDetails(c *gin.Context) {
	var req struct {
		SuggestionID string `json:"suggestion_id"`
		Provider     string `json:"provider"`
		SessionToken string `json:"session_token"`
		ServiceMode  string `json:"service_mode"`
		Side         string `json:"side"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if strings.TrimSpace(req.SuggestionID) == "" || strings.TrimSpace(req.SessionToken) == "" {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if a.limiter != nil {
		if ok, _ := a.limiter.Allow(c.Request.Context(), "address-session:"+req.SessionToken+":details", 20, time.Minute); !ok {
			fail(c, http.StatusTooManyRequests, "rate_limited", "Too many address lookups. Wait a moment and try again.")
			return
		}
	}
	response, err := a.addressSearch.Details(c.Request.Context(), geocoder.DetailsRequest{
		SuggestionID: req.SuggestionID, Provider: req.Provider, SessionToken: req.SessionToken,
		ServiceMode: req.ServiceMode, Side: req.Side, CustomerID: a.addressCustomerID(c),
	})
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (a *API) addressReverse(c *gin.Context) {
	var req struct {
		Latitude     *float64 `json:"latitude"`
		Longitude    *float64 `json:"longitude"`
		Provider     string   `json:"provider"`
		SessionToken string   `json:"session_token"`
		ServiceMode  string   `json:"service_mode"`
		Side         string   `json:"side"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if req.Latitude == nil || req.Longitude == nil ||
		*req.Latitude < -90 || *req.Latitude > 90 || *req.Longitude < -180 || *req.Longitude > 180 {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if req.SessionToken != "" && a.limiter != nil {
		if ok, _ := a.limiter.Allow(c.Request.Context(), "address-session:"+req.SessionToken+":reverse", 20, time.Minute); !ok {
			fail(c, http.StatusTooManyRequests, "rate_limited", "Too many address lookups. Wait a moment and try again.")
			return
		}
	}
	response, err := a.addressSearch.Reverse(c.Request.Context(), geocoder.ReverseRequest{
		Latitude: *req.Latitude, Longitude: *req.Longitude, Provider: req.Provider, SessionToken: req.SessionToken,
		ServiceMode: req.ServiceMode, Side: req.Side, CustomerID: a.addressCustomerID(c),
	})
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	a.setAddressSessionCookie(c, response.SessionToken)
	c.JSON(http.StatusOK, response)
}

func (a *API) addressConfirm(c *gin.Context) {
	var req struct {
		LocationToken string `json:"location_token"`
		CandidateID   string `json:"candidate_id"`
		ServiceMode   string `json:"service_mode"`
		Side          string `json:"side"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	if strings.TrimSpace(req.LocationToken) == "" || strings.TrimSpace(req.CandidateID) == "" {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	response, err := a.addressSearch.Confirm(c.Request.Context(), geocoder.ConfirmRequest{
		LocationToken: req.LocationToken, CandidateID: req.CandidateID, ServiceMode: req.ServiceMode, Side: req.Side,
		CustomerID: a.addressCustomerID(c),
	})
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (a *API) addressSearchHandler(c *gin.Context) {
	var req struct {
		OriginLocationToken      string   `json:"origin_location_token"`
		DestinationLocationToken string   `json:"destination_location_token"`
		ServiceMode              string   `json:"service_mode"`
		WeightKg                 float64  `json:"weight_kg"`
		LengthCM                 *float64 `json:"length_cm"`
		WidthCM                  *float64 `json:"width_cm"`
		HeightCM                 *float64 `json:"height_cm"`
		Category                 string   `json:"category"`
		PickupRequired           bool     `json:"pickup_required"`
		DeliveryRequired         bool     `json:"delivery_required"`
		Sort                     string   `json:"sort"`
		RequestID                string   `json:"request_id"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		a.failAddressSearch(c, geocoder.ErrInvalidInput)
		return
	}
	a.handleMarketplaceSearch(c, marketplaceSearchInput{
		OriginLocationToken: req.OriginLocationToken, DestinationLocationToken: req.DestinationLocationToken,
		ServiceMode: req.ServiceMode, WeightKg: req.WeightKg,
		LengthCM: req.LengthCM, WidthCM: req.WidthCM, HeightCM: req.HeightCM,
		Category: req.Category, PickupRequired: req.PickupRequired, DeliveryRequired: req.DeliveryRequired,
		Sort: req.Sort, RequestID: req.RequestID,
	}, true)
}

func nullableStringPointer(value string) *string {
	return &value
}

func nullableRequestUUID(value string) *uuid.UUID {
	if parsed, err := uuid.Parse(strings.TrimSpace(value)); err == nil {
		return &parsed
	}
	return nil
}

func addressSearchLocationMeta(location geocoder.SearchLocation) gin.H {
	return gin.H{
		"provider":          location.Provider,
		"side":              location.Side,
		"display":           location.Display,
		"resolved_location": geocoder.ToResolvedLocation(location.Result, location.Labels),
	}
}

func addressSearchSnapshot(location geocoder.SearchLocation) gin.H {
	return gin.H{
		"provider":          location.Provider,
		"side":              location.Side,
		"display":           location.Display,
		"resolved_location": geocoder.ToResolvedLocation(location.Result, location.Labels),
		"boundary_status":   string(location.Result.Status),
	}
}
