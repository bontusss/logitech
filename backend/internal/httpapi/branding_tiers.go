package httpapi

import (
	"context"

	"github.com/google/uuid"
)

const (
	defaultBrandPrimary   = "#2b4bff"
	defaultBrandSecondary = "#0a1220"
)

type brandingTier struct {
	LogoURL        *string
	FaviconURL     *string
	CoverImageURL  *string
	PrimaryColor   string
	SecondaryColor string
}

// brandingForPublicPage applies a company's branding on public pages.
func (a *API) brandingForPublicPage(
	ctx context.Context,
	companyID uuid.UUID,
	logo, favicon, cover *string,
	primary, secondary *string,
) brandingTier {
	view := brandingTier{
		LogoURL:        logo,
		FaviconURL:     favicon,
		CoverImageURL:  cover,
		PrimaryColor:   defaultBrandPrimary,
		SecondaryColor: defaultBrandSecondary,
	}
	if primary != nil && hexColorPattern.MatchString(*primary) {
		view.PrimaryColor = *primary
	}
	if secondary != nil && hexColorPattern.MatchString(*secondary) {
		view.SecondaryColor = *secondary
	}
	return view
}
