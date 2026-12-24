package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type foundingPartnersResponse struct {
	Enabled  bool `json:"enabled"`
	Partners []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Initials       string `json:"initials"`
		RegisteredName string `json:"registered_name"`
		Slug           string `json:"slug"`
	} `json:"partners"`
}

func TestPublicFoundingPartnersSection(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Bontus Logistics", "bontus-partner@example.com")
	baseCompanyID := provider.Companies[0].CompanyID

	var ownerID string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT owner_user_id FROM companies WHERE id = $1`, baseCompanyID).Scan(&ownerID))

	// Mark the first company as a founding partner with a CAC registered name.
	_, err := env.pool.Exec(t.Context(), `
		UPDATE companies
		SET founding_partner = true, status = 'verified', cac_business_name = 'Bontus Logistics Nigeria Limited'
		WHERE id = $1`, baseCompanyID)
	require.NoError(t, err)

	// Add six more verified founding partners so the endpoint must pick six at random.
	for i := 2; i <= 7; i++ {
		_, err := env.pool.Exec(t.Context(), `
			INSERT INTO companies (name, slug, business_email, phone, owner_user_id, status, founding_partner, cac_business_name)
			VALUES ($1, $2, $3, '+2348000000000', $4, 'verified', true, $5)`,
			fmt.Sprintf("Partner %d", i), fmt.Sprintf("partner-%d", i),
			fmt.Sprintf("partner-%d@example.com", i), ownerID, fmt.Sprintf("Partner %d Registered Ltd", i))
		require.NoError(t, err)
	}

	rec := do(t, env.router, http.MethodGet, "/api/v1/public/founding-partners", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body foundingPartnersResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.True(t, body.Enabled)
	require.Len(t, body.Partners, 6)
	for _, partner := range body.Partners {
		require.NotEmpty(t, partner.ID)
		require.NotEmpty(t, partner.Initials)
		require.Len(t, partner.Initials, 2)
	}
	// At least one card in the pool is Bontus Logistics with BL and its CAC name.
	foundBontus := false
	for i := 0; i < 20 && !foundBontus; i++ {
		rec = do(t, env.router, http.MethodGet, "/api/v1/public/founding-partners", "", "", nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		for _, partner := range body.Partners {
			if partner.Name == "Bontus Logistics" {
				foundBontus = true
				require.Equal(t, "BL", partner.Initials)
				require.Equal(t, "Bontus Logistics Nigeria Limited", partner.RegisteredName)
			}
		}
	}
	require.True(t, foundBontus, "the random pick should include Bontus Logistics at least once in 20 tries")

	// Admin turns the section off.
	adminToken := createPlatformTestUser(t, env, "homepage-admin@example.com", "Homepage Admin", "admin", "superpass123")
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/settings", adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", adminToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 0,
		"founding_partner_months":         12,
		"show_founding_partners":          false,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var updated struct {
		Settings struct {
			ShowFoundingPartners bool `json:"show_founding_partners"`
		} `json:"settings"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &updated))
	require.False(t, updated.Settings.ShowFoundingPartners)

	rec = do(t, env.router, http.MethodGet, "/api/v1/public/founding-partners", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.False(t, body.Enabled)
	require.Empty(t, body.Partners)

	// Support accounts cannot change the toggle.
	supportToken := createPlatformTestUser(t, env, "homepage-support@example.com", "Homepage Support", "support", "superpass123")
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", supportToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 0,
		"founding_partner_months":         12,
		"show_founding_partners":          true,
	})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestAdminCanMarkFoundingPartnerAfterApproval(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Late Partner", "late-partner@example.com")
	companyID := provider.Companies[0].CompanyID
	adminToken := createPlatformTestUser(t, env, "late-admin@example.com", "Late Admin", "admin", "superpass123")
	supportToken := createPlatformTestUser(t, env, "late-support@example.com", "Late Support", "support", "superpass123")

	// Set a founding partner term first.
	rec := do(t, env.router, http.MethodPut, "/api/v1/admin/settings", adminToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 100,
		"founding_partner_months":         12,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Approve the business first, without founding partner status.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/businesses/"+companyID+"/approve", adminToken, "", map[string]any{
		"founding_partner": false,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var approved struct {
		Company struct {
			Status          string  `json:"status"`
			FoundingPartner bool    `json:"founding_partner"`
			FoundingUntil   *string `json:"founding_partner_until"`
		} `json:"company"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &approved))
	require.Equal(t, "verified", approved.Company.Status)
	require.False(t, approved.Company.FoundingPartner)

	// Support cannot mark a founding partner.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/businesses/"+companyID+"/founding-partner", supportToken, "", map[string]any{
		"founding_partner": true,
	})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	// Admin marks the approved business as a founding partner.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/businesses/"+companyID+"/founding-partner", adminToken, "", map[string]any{
		"founding_partner": true,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &approved))
	require.True(t, approved.Company.FoundingPartner)
	require.NotNil(t, approved.Company.FoundingUntil)

	// Admin can remove it again.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/businesses/"+companyID+"/founding-partner", adminToken, "", map[string]any{
		"founding_partner": false,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &approved))
	require.False(t, approved.Company.FoundingPartner)
	require.Nil(t, approved.Company.FoundingUntil)
}
