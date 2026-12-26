package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/service"
)

// platformSettings is the single row of commission terms the admin dashboard
// edits. Basis points are 1/100th of a percent (250 = 2.5%).
type platformSettings struct {
	PlatformCommissionBPS        int        `json:"platform_commission_bps"`
	FoundingPartnerCommissionBPS int        `json:"founding_partner_commission_bps"`
	FoundingPartnerMonths        int        `json:"founding_partner_months"`
	PartnerCarriersEnabled       bool       `json:"partner_carriers_enabled"`
	PartnerStaleGraceHours       int        `json:"partner_stale_grace_hours"`
	TurnstileEnabled             bool       `json:"turnstile_enabled"`
	ProviderLoginOTPEnabled      bool       `json:"provider_login_otp_enabled"`
	CustomerBookingAccountReq    bool       `json:"customer_booking_account_required"`
	ShipmentChatGraceHours       int        `json:"shipment_chat_grace_hours"`
	ShowFoundingPartners         bool       `json:"show_founding_partners"`
	ShowTestimonials             bool       `json:"show_testimonials"`
	UpdatedAt                    *time.Time `json:"updated_at"`
}

// formatCommissionBPS turns basis points into a short percentage label such as
// "2.5%" or "5%".
func formatCommissionBPS(bps int) string {
	return strconv.FormatFloat(float64(bps)/100, 'f', -1, 64) + "%"
}

func (a *API) loadPlatformSettings(ctx context.Context) (platformSettings, error) {
	var settings platformSettings
	err := a.svc.DB.QueryRow(ctx, `
		SELECT platform_commission_bps, founding_partner_commission_bps,
		       founding_partner_months, partner_carriers_enabled,
		       partner_stale_grace_hours, turnstile_enabled,
		       provider_login_otp_enabled, customer_booking_account_required,
		       shipment_chat_grace_hours, show_founding_partners, show_testimonials,
		       updated_at
		FROM platform_settings WHERE id = true`).Scan(
		&settings.PlatformCommissionBPS,
		&settings.FoundingPartnerCommissionBPS,
		&settings.FoundingPartnerMonths,
		&settings.PartnerCarriersEnabled,
		&settings.PartnerStaleGraceHours,
		&settings.TurnstileEnabled,
		&settings.ProviderLoginOTPEnabled,
		&settings.CustomerBookingAccountReq,
		&settings.ShipmentChatGraceHours,
		&settings.ShowFoundingPartners,
		&settings.ShowTestimonials,
		&settings.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return platformSettings{PlatformCommissionBPS: a.cfg.PlatformCommissionBPS, PartnerStaleGraceHours: 4, TurnstileEnabled: true, ProviderLoginOTPEnabled: true, CustomerBookingAccountReq: true, ShipmentChatGraceHours: 24, ShowFoundingPartners: true, ShowTestimonials: true}, nil
	}
	if err != nil {
		return platformSettings{}, err
	}
	return settings, nil
}

// effectiveCommissionBPS returns the commission rate that applies to a
// company at the given time. Founding partners pay the founding rate until
// their term ends, then move to the standard platform rate.
func (a *API) effectiveCommissionBPS(ctx context.Context, companyID uuid.UUID, at time.Time) int {
	var bps int
	err := a.svc.DB.QueryRow(ctx, `
		SELECT CASE
		         WHEN c.founding_partner
		           AND c.founding_partner_until IS NOT NULL
		           AND $2 < c.founding_partner_until
		         THEN ps.founding_partner_commission_bps
		         ELSE ps.platform_commission_bps
		       END
		FROM companies c
		CROSS JOIN platform_settings ps
		WHERE c.id = $1 AND ps.id = true`, companyID, at).Scan(&bps)
	if err != nil {
		a.log.Warn("could not load the commission rate, using the configured default", "company_id", companyID, "error", err)
		return a.cfg.PlatformCommissionBPS
	}
	return bps
}

func (a *API) adminGetSettings(c *gin.Context) {
	settings, err := a.loadPlatformSettings(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": settings})
}

func (a *API) adminUpdateSettings(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	var req struct {
		PlatformCommissionBPS        *int  `json:"platform_commission_bps"`
		FoundingPartnerCommissionBPS *int  `json:"founding_partner_commission_bps"`
		FoundingPartnerMonths        *int  `json:"founding_partner_months"`
		PartnerCarriersEnabled       *bool `json:"partner_carriers_enabled"`
		PartnerStaleGraceHours       *int  `json:"partner_stale_grace_hours"`
		TurnstileEnabled             *bool `json:"turnstile_enabled"`
		ProviderLoginOTPEnabled      *bool `json:"provider_login_otp_enabled"`
		CustomerBookingAccountReq    *bool `json:"customer_booking_account_required"`
		ShipmentChatGraceHours       *int  `json:"shipment_chat_grace_hours"`
		ShowFoundingPartners         *bool `json:"show_founding_partners"`
		ShowTestimonials             *bool `json:"show_testimonials"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter commission rates and a founding partner duration.")
		return
	}
	if req.PlatformCommissionBPS == nil || req.FoundingPartnerCommissionBPS == nil || req.FoundingPartnerMonths == nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Send the platform rate, founding partner rate and founding partner months.")
		return
	}
	if *req.PlatformCommissionBPS < 0 || *req.PlatformCommissionBPS > 10000 ||
		*req.FoundingPartnerCommissionBPS < 0 || *req.FoundingPartnerCommissionBPS > 10000 {
		fail(c, http.StatusBadRequest, "invalid_commission", "A commission rate must be between 0% and 100%.")
		return
	}
	if *req.FoundingPartnerMonths < 0 || *req.FoundingPartnerMonths > 120 {
		fail(c, http.StatusBadRequest, "invalid_duration", "The founding partner term must be between 0 and 120 months.")
		return
	}
	if req.ShipmentChatGraceHours != nil && (*req.ShipmentChatGraceHours < 0 || *req.ShipmentChatGraceHours > 720) {
		fail(c, http.StatusBadRequest, "invalid_grace_hours", "The shipment chat grace period must be between 0 and 720 hours.")
		return
	}
	if req.PartnerStaleGraceHours != nil && (*req.PartnerStaleGraceHours < 0 || *req.PartnerStaleGraceHours > 168) {
		fail(c, http.StatusBadRequest, "invalid_grace_hours", "The partner stale grace period must be between 0 and 168 hours.")
		return
	}
	var updatedBy *uuid.UUID
	if user, ok := currentUser(c); ok {
		updatedBy = &user.ID
	}
	var settings platformSettings
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		INSERT INTO platform_settings
			(id, platform_commission_bps, founding_partner_commission_bps,
			 founding_partner_months, partner_carriers_enabled,
			 partner_stale_grace_hours, turnstile_enabled,
			 provider_login_otp_enabled, customer_booking_account_required,
			 shipment_chat_grace_hours, show_founding_partners, show_testimonials,
			 updated_at, updated_by)
		VALUES (true, $1, $2, $3, COALESCE($4::boolean, false),
		        COALESCE($5::integer, 4), COALESCE($6::boolean, true),
		        COALESCE($7::boolean, true), COALESCE($8::boolean, true),
		        COALESCE($9::integer, 24), COALESCE($10::boolean, true),
		        COALESCE($11::boolean, true), now(), $12)
		ON CONFLICT (id) DO UPDATE SET
			platform_commission_bps = EXCLUDED.platform_commission_bps,
			founding_partner_commission_bps = EXCLUDED.founding_partner_commission_bps,
			founding_partner_months = EXCLUDED.founding_partner_months,
			partner_carriers_enabled = COALESCE($4::boolean, platform_settings.partner_carriers_enabled),
			partner_stale_grace_hours = COALESCE($5::integer, platform_settings.partner_stale_grace_hours),
			turnstile_enabled = COALESCE($6::boolean, platform_settings.turnstile_enabled),
			provider_login_otp_enabled = COALESCE($7::boolean, platform_settings.provider_login_otp_enabled),
			customer_booking_account_required = COALESCE($8::boolean, platform_settings.customer_booking_account_required),
			shipment_chat_grace_hours = COALESCE($9::integer, platform_settings.shipment_chat_grace_hours),
			show_founding_partners = COALESCE($10::boolean, platform_settings.show_founding_partners),
			show_testimonials = COALESCE($11::boolean, platform_settings.show_testimonials),
			updated_at = now(),
			updated_by = EXCLUDED.updated_by
		RETURNING platform_commission_bps, founding_partner_commission_bps,
		          founding_partner_months, partner_carriers_enabled,
		          partner_stale_grace_hours, turnstile_enabled,
		          provider_login_otp_enabled, customer_booking_account_required,
		          shipment_chat_grace_hours, show_founding_partners, show_testimonials,
		          updated_at`,
		*req.PlatformCommissionBPS, *req.FoundingPartnerCommissionBPS,
		*req.FoundingPartnerMonths, req.PartnerCarriersEnabled,
		req.PartnerStaleGraceHours, req.TurnstileEnabled,
		req.ProviderLoginOTPEnabled, req.CustomerBookingAccountReq,
		req.ShipmentChatGraceHours, req.ShowFoundingPartners, req.ShowTestimonials, updatedBy,
	).Scan(
		&settings.PlatformCommissionBPS,
		&settings.FoundingPartnerCommissionBPS,
		&settings.FoundingPartnerMonths,
		&settings.PartnerCarriersEnabled,
		&settings.PartnerStaleGraceHours,
		&settings.TurnstileEnabled,
		&settings.ProviderLoginOTPEnabled,
		&settings.CustomerBookingAccountReq,
		&settings.ShipmentChatGraceHours,
		&settings.ShowFoundingPartners,
		&settings.ShowTestimonials,
		&settings.UpdatedAt,
	)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:   actorID(c),
		Action:    "admin.platform_settings_updated",
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Metadata: map[string]any{
			"platform_commission_bps":           settings.PlatformCommissionBPS,
			"founding_partner_commission_bps":   settings.FoundingPartnerCommissionBPS,
			"founding_partner_months":           settings.FoundingPartnerMonths,
			"partner_carriers_enabled":          settings.PartnerCarriersEnabled,
			"partner_stale_grace_hours":         settings.PartnerStaleGraceHours,
			"turnstile_enabled":                 settings.TurnstileEnabled,
			"provider_login_otp_enabled":        settings.ProviderLoginOTPEnabled,
			"customer_booking_account_required": settings.CustomerBookingAccountReq,
			"shipment_chat_grace_hours":         settings.ShipmentChatGraceHours,
			"show_founding_partners":            settings.ShowFoundingPartners,
			"show_testimonials":                 settings.ShowTestimonials,
		},
	})
	c.JSON(http.StatusOK, gin.H{"settings": settings})
}
