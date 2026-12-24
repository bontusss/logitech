package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type publicFoundingPartner struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Initials       string `json:"initials"`
	RegisteredName string `json:"registered_name"`
	Slug           string `json:"slug"`
}

// partnerInitials builds the short mark used on the partner card. "Bontus
// Logistics" becomes "BL". A single word uses its first two letters.
func partnerInitials(name string) string {
	words := strings.Fields(name)
	letters := make([]rune, 0, 2)
	for _, word := range words {
		for _, r := range word {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				letters = append(letters, unicode.ToUpper(r))
				break
			}
		}
		if len(letters) == 2 {
			break
		}
	}
	if len(letters) == 1 && len(words) == 1 {
		runes := []rune(words[0])
		if len(runes) > 1 {
			letters = append(letters, unicode.ToUpper(runes[1]))
		}
	}
	return string(letters)
}

// foundingPartnersSectionEnabled reports whether the homepage section shows.
// It defaults to true when the settings row or column value is missing.
func (a *API) foundingPartnersSectionEnabled(c *gin.Context) bool {
	var enabled bool
	err := a.svc.DB.QueryRow(c.Request.Context(),
		`SELECT show_founding_partners FROM platform_settings WHERE id = true`).Scan(&enabled)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not load the founding partners section setting", "error", err)
		}
		return true
	}
	return enabled
}

// publicFoundingPartners returns up to six random verified founding partners
// for the homepage. Registered names come from the CAC record and are never
// replaced by the trade name.
func (a *API) publicFoundingPartners(c *gin.Context) {
	if !a.foundingPartnersSectionEnabled(c) {
		c.JSON(http.StatusOK, gin.H{"enabled": false, "partners": []publicFoundingPartner{}})
		return
	}
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, name, COALESCE(cac_business_name, ''), slug::text
		FROM companies
		WHERE founding_partner = true
		  AND deleted_at IS NULL
		  AND status = 'verified'
		ORDER BY random()
		LIMIT 6`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()

	partners := make([]publicFoundingPartner, 0, 6)
	for rows.Next() {
		var partner publicFoundingPartner
		if err := rows.Scan(&partner.ID, &partner.Name, &partner.RegisteredName, &partner.Slug); err != nil {
			a.handleServiceError(c, err)
			return
		}
		partner.RegisteredName = strings.TrimSpace(partner.RegisteredName)
		partner.Initials = partnerInitials(partner.Name)
		partners = append(partners, partner)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": true, "partners": partners})
}
