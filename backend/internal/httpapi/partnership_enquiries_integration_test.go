package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func validPartnershipEnquiry() map[string]any {
	return map[string]any{
		"organisation_name":    "Aba Traders Association",
		"contact_name":         "Chinedu Eze",
		"business_email":       "partnerships@abatraders.example",
		"phone":                "+2348012345678",
		"organisation_type":    "association",
		"website":              "abatraders.example",
		"partnership_category": "business_associations",
		"message":              "We want to offer our members a BOL shipping benefit and a simple onboarding guide.",
	}
}

func TestPartnershipEnquirySubmissionAndAdminReview(t *testing.T) {
	env := newTestEnv(t)
	adminToken := createPlatformTestUser(t, env, "partner-admin@example.com", "Partner Admin", "admin", "superpass123")
	supportToken := createPlatformTestUser(t, env, "partner-support@example.com", "Partner Support", "support", "superpass123")

	// Validation: required fields, email, phone, type, category and message length.
	invalidCases := []map[string]any{
		func() map[string]any { b := validPartnershipEnquiry(); delete(b, "organisation_name"); return b }(),
		func() map[string]any { b := validPartnershipEnquiry(); b["contact_name"] = "A"; return b }(),
		func() map[string]any { b := validPartnershipEnquiry(); b["business_email"] = "not-an-email"; return b }(),
		func() map[string]any { b := validPartnershipEnquiry(); b["phone"] = "123"; return b }(),
		func() map[string]any { b := validPartnershipEnquiry(); b["organisation_type"] = "unknown"; return b }(),
		func() map[string]any {
			b := validPartnershipEnquiry()
			b["partnership_category"] = "not_a_category"
			return b
		}(),
		func() map[string]any { b := validPartnershipEnquiry(); b["message"] = "Too short."; return b }(),
		func() map[string]any { b := validPartnershipEnquiry(); b["website"] = "http://"; return b }(),
	}
	for _, body := range invalidCases {
		rec := do(t, env.router, http.MethodPost, "/api/v1/public/partnership-enquiries", "", "", body)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	// Honeypot submissions look successful but save nothing.
	bot := validPartnershipEnquiry()
	bot["company_fax"] = "spam"
	rec := do(t, env.router, http.MethodPost, "/api/v1/public/partnership-enquiries", "", "", bot)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var count int
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT count(*)::int FROM partnership_enquiries`).Scan(&count))
	require.Equal(t, 0, count)

	// A real submission is stored with its details and contact person.
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partnership-enquiries", "", "", validPartnershipEnquiry())
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Enquiry struct {
			ID string `json:"id"`
		} `json:"enquiry"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.NotEmpty(t, created.Enquiry.ID)
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT count(*)::int FROM partnership_enquiries`).Scan(&count))
	require.Equal(t, 1, count)
	var stored struct {
		OrganisationName string
		Website          *string
		Status           string
		Email            string
	}
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT organisation_name, website, status, business_email::text
		FROM partnership_enquiries WHERE id = $1`, created.Enquiry.ID,
	).Scan(&stored.OrganisationName, &stored.Website, &stored.Status, &stored.Email))
	require.Equal(t, "Aba Traders Association", stored.OrganisationName)
	require.Equal(t, "https://abatraders.example", *stored.Website)
	require.Equal(t, "new", stored.Status)
	require.Equal(t, "partnerships@abatraders.example", stored.Email)

	// Admin list shows the enquiry; search and status filters work.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/partnership-enquiries?q=Traders", adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var list struct {
		Enquiries []struct {
			ID               string `json:"id"`
			Status           string `json:"status"`
			OrganisationType string `json:"organisation_type"`
			Category         string `json:"partnership_category"`
		} `json:"enquiries"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list.Enquiries, 1)
	require.Equal(t, "association", list.Enquiries[0].OrganisationType)
	require.Equal(t, "business_associations", list.Enquiries[0].Category)

	// Support accounts can read but cannot change the status.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/partnership-enquiries", supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/partnership-enquiries/"+created.Enquiry.ID, supportToken, "", map[string]any{
		"status": "in_review",
	})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	// Admin moves it to in review with a note.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/partnership-enquiries/"+created.Enquiry.ID, adminToken, "", map[string]any{
		"status":     "in_review",
		"admin_note": "Called the contact. Send the partner pack.",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var updated struct {
		Enquiry struct {
			Status    string `json:"status"`
			AdminNote string `json:"admin_note"`
		} `json:"enquiry"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &updated))
	require.Equal(t, "in_review", updated.Enquiry.Status)
	require.Equal(t, "Called the contact. Send the partner pack.", updated.Enquiry.AdminNote)

	// Invalid status is rejected.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/partnership-enquiries/"+created.Enquiry.ID, adminToken, "", map[string]any{
		"status": "done",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// The change is in the global audit log.
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT count(*)::int FROM audit_logs
		WHERE action = 'admin.partnership_enquiry_updated' AND entity_id = $1`, created.Enquiry.ID).Scan(&count))
	require.Equal(t, 1, count)

	// Non-platform users cannot use the admin list.
	require.Equal(t, http.StatusUnauthorized, do(t, env.router, http.MethodGet, "/api/v1/admin/partnership-enquiries", "", "", nil).Code)
}
