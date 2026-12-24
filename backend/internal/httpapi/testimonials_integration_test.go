package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type testimonialItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	UserType  string `json:"user_type"`
	Rating    int    `json:"rating"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
	SortOrder int    `json:"sort_order"`
}

func TestTestimonialsCRUDAndVisibility(t *testing.T) {
	env := newTestEnv(t)
	adminToken := createPlatformTestUser(t, env, "testimonial-admin@example.com", "Testimonial Admin", "admin", "superpass123")
	supportToken := createPlatformTestUser(t, env, "testimonial-support@example.com", "Testimonial Support", "support", "superpass123")

	// Support can read the admin list but cannot create.
	rec := do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", supportToken, "", map[string]any{
		"name": "Blocked", "user_type": "shipper", "rating": 5, "body": "Should not save.",
	})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/testimonials", supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Validation: invalid type, rating and empty text are rejected.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", adminToken, "", map[string]any{
		"name": "Bad", "user_type": "driver", "rating": 5, "body": "Wrong type.",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", adminToken, "", map[string]any{
		"name": "Bad", "user_type": "shipper", "rating": 6, "body": "Wrong rating.",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", adminToken, "", map[string]any{
		"name": "Bad", "user_type": "shipper", "rating": 5, "body": "   ",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// Create two testimonials, one hidden.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", adminToken, "", map[string]any{
		"name": "Adaeze Okafor", "user_type": "shipper", "rating": 5,
		"body": "I can see the price before I send my goods.", "sort_order": 2,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Testimonial testimonialItem `json:"testimonial"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	firstID := created.Testimonial.ID
	require.NotEmpty(t, firstID)
	require.True(t, created.Testimonial.Published)

	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/testimonials", adminToken, "", map[string]any{
		"name": "Swift Logistics", "user_type": "partner", "rating": 4,
		"body": "Bookings arrive in one place.", "published": false, "sort_order": 1,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	secondID := created.Testimonial.ID

	// Public list shows only the published testimonial when the section is on.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/testimonials", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var public struct {
		Enabled      bool              `json:"enabled"`
		Testimonials []testimonialItem `json:"testimonials"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &public))
	require.True(t, public.Enabled)
	require.Len(t, public.Testimonials, 1)
	require.Equal(t, "Adaeze Okafor", public.Testimonials[0].Name)

	// Publish the second one; sort_order puts it first.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/testimonials/"+secondID, adminToken, "", map[string]any{
		"published": true,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/testimonials", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &public))
	require.Len(t, public.Testimonials, 2)
	require.Equal(t, "Swift Logistics", public.Testimonials[0].Name)

	// Edit the first testimonial.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/testimonials/"+firstID, adminToken, "", map[string]any{
		"name": "Adaeze O.", "rating": 4, "body": "Updated text.",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.Equal(t, "Adaeze O.", created.Testimonial.Name)
	require.Equal(t, 4, created.Testimonial.Rating)

	// Admin turns the section off.
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", adminToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 0,
		"founding_partner_months":         12,
		"show_testimonials":               false,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/testimonials", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &public))
	require.False(t, public.Enabled)
	require.Empty(t, public.Testimonials)

	// Delete one testimonial and confirm it is gone from the admin list.
	rec = do(t, env.router, http.MethodDelete, "/api/v1/admin/testimonials/"+secondID, adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/testimonials", adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var list struct {
		Testimonials     []testimonialItem `json:"testimonials"`
		ShowTestimonials bool              `json:"show_testimonials"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list.Testimonials, 1)
	require.False(t, list.ShowTestimonials)
	rec = do(t, env.router, http.MethodDelete, "/api/v1/admin/testimonials/"+secondID, adminToken, "", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)

	// Restore the section for other tests.
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", adminToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 0,
		"founding_partner_months":         12,
		"show_testimonials":               true,
	})
	require.Equal(t, http.StatusOK, rec.Code)
}
