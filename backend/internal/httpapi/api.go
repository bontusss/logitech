package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/auth"
	"github.com/bol-platform/backend/internal/chat"
	"github.com/bol-platform/backend/internal/config"
	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/geo"
	"github.com/bol-platform/backend/internal/geocoder"
	"github.com/bol-platform/backend/internal/ratelimit"
	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/storage"
	"github.com/bol-platform/backend/internal/turnstile"
	"github.com/bol-platform/backend/internal/web"
)

const (
	accessCookieName  = "bol_access"
	refreshCookieName = "bol_refresh"
	refreshCookiePath = "/api/v1/auth"
)

type API struct {
	cfg           *config.Config
	svc           *service.Service
	auth          *auth.Manager
	limiter       *ratelimit.Limiter
	log           *slog.Logger
	turnstile     *turnstile.Verifier
	chatHub       *chat.Hub
	addressSearch *geocoder.Service
}

func New(cfg *config.Config, svc *service.Service, authManager *auth.Manager, limiter *ratelimit.Limiter, log *slog.Logger) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	api := &API{
		cfg:       cfg,
		svc:       svc,
		auth:      authManager,
		limiter:   limiter,
		log:       log,
		turnstile: turnstile.New(cfg.TurnstileSecret, cfg.TurnstileHostnames),
	}
	api.chatHub = chat.NewHub(svc.Redis, log)
	api.chatHub.Start(context.Background())
	geoStore := geo.NewPostgresStore(svc.DB)
	geoService := geo.NewService(geoStore, geoStore, geoStore)
	addressSessionTTL := cfg.AddressSearchSessionTTL
	if addressSessionTTL <= 0 {
		addressSessionTTL = 30 * time.Minute
	}
	api.addressSearch = geocoder.NewService(geocoder.Deps{
		Store:    geocoder.NewStore(svc.DB),
		Geo:      geoService,
		GeoStore: geoStore,
		Signer:   geocoder.NewSigner(cfg.AddressSearchTokenSecret),
		Providers: map[string]geocoder.Provider{
			geocoder.ProviderGeoapify: geocoder.NewGeoapify(cfg.GeoapifyAPIKey, cfg.GeoapifyBaseURL, 0, nil),
			geocoder.ProviderGoogle:   geocoder.NewGoogle(cfg.GoogleMapsServerKey, cfg.GoogleProviderEnabled, cfg.GooglePlacesBaseURL, 0, nil),
		},
		ActiveProvider:   cfg.AddressSearchProvider,
		GeoapifyDailyCap: cfg.GeoapifyDailyCreditCap,
		GeoapifyRPS:      cfg.GeoapifyRPS,
		GoogleDailyCap:   cfg.GoogleDailyRequestCap,
		SessionTTL:       addressSessionTTL,
		Log:              log,
	})

	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), api.requestLogger(), api.securityHeaders(), api.cors(), api.originGuard())

	r.GET("/health", api.health)

	v1 := r.Group("/api/v1")

	authRoutes := v1.Group("/auth")
	authRoutes.POST("/register", api.rateLimit("register", 10), api.registerCustomer)
	authRoutes.POST("/login", api.rateLimit("login", 10), api.login)
	authRoutes.POST("/login/verify", api.rateLimit("login-verify", 10), api.verifyLoginCode)
	authRoutes.POST("/login/resend", api.rateLimit("login-resend", 3), api.resendLoginCode)
	authRoutes.GET("/google/start", api.rateLimit("google-start", 20), api.googleAuthStart)
	authRoutes.GET("/google/callback", api.rateLimit("google-callback", 30), api.googleAuthCallback)
	authRoutes.POST("/refresh", api.rateLimit("refresh", 30), api.refresh)
	authRoutes.POST("/logout", api.rateLimit("logout", 30), api.logout)
	authRoutes.POST("/forgot-password", api.rateLimit("forgot-password", 5), api.forgotPassword)
	authRoutes.POST("/reset-password", api.rateLimit("reset-password", 10), api.resetPassword)
	authRoutes.POST("/verify-email", api.rateLimit("verify-email", 10), api.verifyEmail)

	// Company registration is public: it creates the owner account and company
	// in a single transaction.
	v1.POST("/companies", api.rateLimit("company-register", 5), api.registerCompany)

	v1.GET("/public/branding", api.publicBranding)
	v1.GET("/public/config", api.optionalAuth(), api.publicConfig)
	v1.GET("/public/founding-partners", api.rateLimit("public-founding-partners", 60), api.publicFoundingPartners)
	v1.GET("/public/testimonials", api.rateLimit("public-testimonials", 60), api.publicTestimonials)
	v1.GET("/public/manifest", api.publicManifest)
	v1.GET("/public/companies/:subdomain", api.publicCompany)
	v1.GET("/public/book/:slug", api.rateLimit("public-booking-page", 60), api.publicBookingPage)
	v1.GET("/public/book/:slug/zone-routes", api.rateLimit("public-booking-zone-routes", 60), api.publicBookingZoneRoutes)
	v1.GET("/public/zones", api.rateLimit("public-zones", 120), api.listGeoZones)
	v1.GET("/public/zones/reachable", api.rateLimit("public-reachable-zones", 120), api.listReachableZones)
	v1.GET("/public/marketplace/coverage", api.rateLimit("public-marketplace-coverage", 120), api.marketplaceCoverage)
	v1.GET("/public/zones/dropoff-destinations", api.rateLimit("public-dropoff-zones", 120), api.listDropoffDestinationZones)
	v1.POST("/public/book/:slug/reviews", api.rateLimit("public-booking-review", 5), api.optionalAuth(), api.submitPublicReview)
	// Plunk workflow webhooks keep delivery/bounce state in the email outbox.
	v1.POST("/webhooks/plunk", api.rateLimit("plunk-webhook", 240), api.plunkWebhook)
	// WhatsApp delivery-status webhooks. Both providers stay registered so
	// switching provider is only an environment change; configure the one in
	// use and leave the other unconfigured.
	v1.GET("/webhooks/whatsapp/meta", api.verifyMetaWhatsAppWebhook)
	v1.POST("/webhooks/whatsapp/meta", api.rateLimit("whatsapp-meta-webhook", 240), api.metaWhatsAppWebhook)
	v1.POST("/webhooks/whatsapp/waha", api.rateLimit("whatsapp-waha-webhook", 240), api.wahaWhatsAppWebhook)
	v1.POST("/webhooks/paystack", api.rateLimit("paystack-webhook", 240), api.paystackWebhook)

	marketplace := v1.Group("/marketplace")
	marketplace.GET("/locations", api.rateLimit("marketplace-locations", 60), api.marketplaceLocations)
	marketplace.GET("/providers", api.rateLimit("marketplace-providers", 60), api.marketplaceProviders)
	marketplace.GET("/providers/:slug", api.rateLimit("marketplace-provider", 60), api.marketplaceProvider)
	marketplace.GET("/providers/:slug/services", api.rateLimit("marketplace-provider-services", 60), api.marketplaceProviderServices)
	marketplace.POST("/search", api.rateLimit("marketplace-search", 30), api.optionalAuth(), api.marketplaceSearch)
	marketplace.POST("/address/autocomplete", api.rateLimit("address-autocomplete", 60), api.optionalAuth(), api.addressAutocomplete)
	marketplace.POST("/address/details", api.rateLimit("address-details", 60), api.optionalAuth(), api.addressDetails)
	marketplace.POST("/address/reverse", api.rateLimit("address-reverse", 60), api.optionalAuth(), api.addressReverse)
	marketplace.POST("/address/confirm", api.rateLimit("address-confirm", 60), api.optionalAuth(), api.addressConfirm)
	marketplace.POST("/address/search", api.rateLimit("address-search", 30), api.optionalAuth(), api.addressSearchHandler)
	marketplace.POST("/coverage", api.rateLimit("public-marketplace-coverage", 120), api.optionalAuth(), api.marketplaceCoverageWithAddresses)
	marketplace.GET("/quotes/:reference", api.rateLimit("marketplace-quote", 60), api.marketplaceQuote)
	marketplace.POST("/quotes", api.rateLimit("marketplace-quote-select", 30), api.optionalAuth(), api.selectMarketplaceQuote)
	v1.POST("/public/book/:slug/uploads", api.rateLimit("public-booking-upload", 20), api.presignPublicBookingUpload)
	v1.POST("/public/book/:slug/uploads/:id/complete", api.rateLimit("public-booking-upload-complete", 30), api.completePublicBookingUpload)
	v1.POST("/public/book/:slug/bookings", api.rateLimit("public-booking-create", 10), api.optionalAuth(), api.createPublicBooking)
	// Legacy guest bookings created before accounts became mandatory can still
	// be claimed; new bookings are always created against an account.
	v1.POST("/public/bookings/:reference/claim", api.rateLimit("public-booking-claim", 10), api.optionalAuth(), api.claimPublicBooking)
	v1.POST("/public/partnership-enquiries", api.rateLimit("partnership-enquiry", 5), api.submitPartnershipEnquiry)
	v1.GET("/public/receipts/:token", api.rateLimit("public-receipt", 60), api.publicReceipt)
	v1.POST("/public/riders/:token/deliveries/:id/verify-delivery", api.rateLimit("driver-delivery-verify", 20), api.verifyDeliveryByDriver)
	v1.GET("/public/riders/:token/deliveries/:id/chat", api.getShipmentChat)
	v1.POST("/public/riders/:token/deliveries/:id/chat/messages", api.rateLimit("rider-chat-send", 60), api.sendShipmentChatMessage)
	v1.POST("/public/riders/:token/deliveries/:id/chat/read", api.markShipmentChatRead)
	v1.POST("/public/riders/:token/deliveries/:id/chat/attachments/presign", api.presignShipmentChatAttachment)
	v1.POST("/public/riders/:token/deliveries/:id/chat/attachments/:fileId/complete", api.completeShipmentChatAttachment)
	v1.GET("/public/riders/:token/deliveries/:id/chat/ws", api.shipmentChatWS)
	v1.GET("/public/riders/:token", api.rateLimit("driver-portal", 60), api.driverPortal)
	v1.POST("/public/riders/:token/location", api.rateLimit("driver-location", 120), api.updateDriverLocation)
	v1.DELETE("/public/riders/:token/location", api.rateLimit("driver-location-stop", 30), api.stopDriverLocation)
	v1.GET("/public/tracking/:code", api.rateLimit("public-tracking", 60), api.publicTracking)
	// Partner leg link: token-only page, rate limited, no account. It shows
	// only the leg cities, reference and waybill; no customer details.
	v1.GET("/public/partner-leg/:token", api.rateLimit("public-partner-leg", 60), api.getPublicPartnerLeg)
	v1.POST("/public/partner-leg/:token/received", api.rateLimit("public-partner-leg-received", 20), api.receivePublicPartnerLeg)
	v1.POST("/public/partner-leg/:token/delivered", api.rateLimit("public-partner-leg-delivered", 20), api.deliverPublicPartnerLeg)
	v1.GET("/invitations/:token", api.rateLimit("invitation-preview", 30), api.previewInvitation)
	v1.POST("/invitations/:token/accept", api.rateLimit("invitation-accept", 10), api.acceptInvitation)

	authed := v1.Group("", api.requireAuth())

	// Shipment-specific chat. One conversation per shipment, separate from the
	// general BOL support chat. Auth is checked per shipment participation.
	authed.GET("/shipments/chat/unread", api.shipmentChatUnread)
	authed.GET("/shipments/:deliveryId/chat", api.getShipmentChat)
	authed.POST("/shipments/:deliveryId/chat/messages", api.rateLimit("shipment-chat-send", 60), api.sendShipmentChatMessage)
	authed.POST("/shipments/:deliveryId/chat/read", api.markShipmentChatRead)
	authed.POST("/shipments/:deliveryId/chat/attachments/presign", api.presignShipmentChatAttachment)
	authed.POST("/shipments/:deliveryId/chat/attachments/:fileId/complete", api.completeShipmentChatAttachment)
	v1.GET("/shipments/:deliveryId/chat/ws", api.shipmentChatWS)
	authed.GET("/users/me", api.getMe)
	authed.PATCH("/users/me", api.updateMe)
	// In-app notifications and browser push work for every signed-in user.
	authed.GET("/notifications", api.listNotifications)
	authed.GET("/notifications/unread-count", api.notificationUnreadCount)
	authed.POST("/notifications/read", api.markNotificationRead)
	authed.POST("/notifications/read-all", api.markAllNotificationsRead)
	authed.GET("/notifications/preferences", api.notificationPreferences)
	authed.PUT("/notifications/preferences", api.updateNotificationPreferences)
	authed.GET("/notifications/push/config", api.notificationPushConfig)
	authed.POST("/notifications/push/subscribe", api.subscribePushNotifications)
	authed.DELETE("/notifications/push/subscribe", api.unsubscribePushNotifications)
	authed.POST("/auth/email/resend-verification", api.rateLimit("resend-verification", 3), api.resendEmailVerification)
	authed.POST("/auth/whatsapp/send-code", api.rateLimit("whatsapp-send-code", 5), api.sendWhatsAppCode)
	authed.POST("/auth/whatsapp/verify-code", api.rateLimit("whatsapp-verify-code", 10), api.verifyWhatsAppCode)
	authed.GET("/auth/2fa", api.twoFactorStatus)
	authed.POST("/auth/2fa/setup", api.rateLimit("2fa-setup", 5), api.setupTwoFactor)
	authed.POST("/auth/2fa/enable", api.rateLimit("2fa-enable", 10), api.enableTwoFactor)
	authed.POST("/auth/2fa/recovery-codes", api.rateLimit("2fa-recovery", 5), api.regenerateRecoveryCodes)
	authed.POST("/auth/2fa/disable", api.rateLimit("2fa-disable", 10), api.disableTwoFactor)
	authed.POST("/auth/2fa/dismiss-prompt", api.rateLimit("2fa-prompt", 10), api.dismissTwoFactorPrompt)
	authed.POST("/companies/setup", api.rateLimit("company-setup", 5), api.setupCompany)

	customer := authed.Group("/customer")
	customer.GET("/overview", api.getCustomerOverview)
	customer.GET("/financials", api.getCustomerFinancials)
	customer.GET("/bookings", api.listCustomerBookings)
	customer.GET("/bookings/:id", api.getCustomerBooking)
	customer.POST("/bookings/:id/cancel", api.cancelCustomerBooking)
	customer.POST("/bookings/:id/quote/accept", api.rateLimit("customer-quote-accept", 20), api.customerAcceptRevisedQuote)
	customer.POST("/bookings/:id/quote/reject", api.rateLimit("customer-quote-reject", 20), api.customerRejectRevisedQuote)
	customer.POST("/bookings/:id/payment", api.rateLimit("booking-payment-start", 20), api.initiateBookingPayment)
	customer.POST("/bookings/:id/payment/verify", api.rateLimit("booking-payment-verify", 30), api.verifyBookingPayment)
	customer.GET("/bookings/:id/receipt", api.bookingReceipt)
	customer.POST("/bookings/:id/issues", api.createCustomerIssue)
	customer.GET("/issues", api.listCustomerIssues)
	customer.GET("/addresses", api.listCustomerAddresses)
	customer.POST("/addresses", api.createCustomerAddress)
	customer.PATCH("/addresses/:id", api.updateCustomerAddress)
	customer.DELETE("/addresses/:id", api.deleteCustomerAddress)
	customer.GET("/favourites", api.listCustomerFavourites)
	customer.POST("/favourites/:companyId", api.addCustomerFavourite)
	customer.DELETE("/favourites/:companyId", api.removeCustomerFavourite)
	customer.GET("/recurring-shipments", api.listCustomerRecurringShipments)
	customer.POST("/recurring-shipments", api.createCustomerRecurringShipment)
	customer.DELETE("/recurring-shipments/:id", api.deleteCustomerRecurringShipment)
	customer.GET("/quotes", api.listCustomerQuotes)
	customer.GET("/quotes/:reference", api.getCustomerQuote)
	customer.POST("/quotes/:reference/select", api.selectCustomerQuote)

	admin := authed.Group("/admin", api.requirePlatformAdmin())
	admin.GET("/overview", api.adminOverview)
	admin.GET("/businesses", api.listAdminBusinesses)
	admin.GET("/businesses/:id", api.adminBusinessDetail)
	admin.PATCH("/businesses/:id", api.updateAdminBusiness)
	admin.PATCH("/customers/:id", api.updateAdminCustomer)
	admin.GET("/activity-logs", api.listAdminActivityLogs)
	// Shipment chat moderation. Any platform account can read and flag.
	// Replies (intervention) are limited to admin roles in the chat handlers.
	admin.GET("/shipment-chats", api.listAdminShipmentChats)
	admin.GET("/shipment-chats/:deliveryId", api.getAdminShipmentChat)
	admin.POST("/shipment-chats/:deliveryId/flags", api.createAdminChatFlag)
	admin.PATCH("/shipment-chats/flags/:flagId", api.updateAdminChatFlag)
	admin.GET("/testimonials", api.adminListTestimonials)
	admin.POST("/testimonials", api.createAdminTestimonial)
	admin.PATCH("/testimonials/:id", api.updateAdminTestimonial)
	admin.DELETE("/testimonials/:id", api.deleteAdminTestimonial)
	admin.GET("/partnership-enquiries", api.adminListPartnershipEnquiries)
	admin.PATCH("/partnership-enquiries/:id", api.adminUpdatePartnershipEnquiry)
	admin.POST("/businesses/:id/approve", api.approveProvider)
	admin.POST("/businesses/:id/suspend", api.suspendBusiness)
	admin.POST("/businesses/:id/activate", api.activateBusiness)
	admin.POST("/businesses/:id/founding-partner", api.setAdminFoundingPartner)
	admin.POST("/businesses/:id/branches/:branchId/status", api.setAdminBranchStatus)
	admin.GET("/emails", api.listEmailJobs)
	admin.GET("/emails/stats", api.adminEmailStats)
	admin.GET("/emails/settings", api.adminEmailSettings)
	admin.POST("/emails/retry/:id", api.retryEmailJob)
	admin.POST("/providers/:id/approve", api.approveProvider)
	admin.GET("/settings", api.adminGetSettings)
	admin.PUT("/settings", api.adminUpdateSettings)
	admin.GET("/settlements", api.adminSettlements)
	admin.GET("/partner-carriers/stale", api.adminListStalePartnerLegs)
	admin.POST("/payouts/run", api.runPayoutsNow)
	admin.POST("/payouts/:id/retry", api.retryProviderPayout)
	admin.POST("/bookings/:id/verify-delivery", api.adminVerifyDelivery)
	admin.POST("/bookings/:id/refund", api.adminRefundBooking)
	admin.POST("/bookings/:id/dispute", api.adminSetBookingDispute)
	admin.POST("/admins", api.requireSuperAdmin(), api.createPlatformAdmin)
	company := authed.Group("/companies/me", api.requireCompany())
	company.GET("", api.getCompany)
	company.PATCH("", api.requirePermission("company.update"), api.updateCompany)
	company.GET("/settings", api.getCompanySettings)
	company.PATCH("/settings", api.requirePermission("company.settings.manage"), api.updateCompanySettings)
	company.PATCH("/branding", api.requirePermission("branding.manage"), api.updateBranding)
	// Uploads are presigned: the browser PUTs the file directly to R2 and only
	// metadata reaches the API.
	company.POST("/uploads/branding", api.requirePermission("branding.manage"),
		api.presignCompanyUpload(storage.KindLogo, storage.KindFavicon, storage.KindBanner))
	company.POST("/uploads", api.requirePermission("company.update"),
		api.presignCompanyUpload(storage.KindCompanyPhoto, storage.KindAvatar, storage.KindPackagePhoto,
			storage.KindDeliveryProof, storage.KindManifest, storage.KindInvoice, storage.KindDocument))
	company.POST("/uploads/:id/complete", api.completeCompanyUpload)
	company.DELETE("/uploads/:id", api.deleteCompanyUpload)
	company.GET("/files/:id", api.companyFile)
	company.POST("/submit-verification", api.requirePermission("company.update"), api.submitVerification)

	company.GET("/subdomain", api.requirePermission("subdomain.manage"), api.getCompanySubdomain)
	company.GET("/subdomain/availability", api.requirePermission("subdomain.manage"), api.checkSubdomain)
	company.PUT("/subdomain", api.requirePermission("subdomain.manage"), api.updateSubdomain)

	company.GET("/marketplace", api.requirePermission("company.settings.manage"), api.getCompanyMarketplaceSettings)
	company.PUT("/marketplace", api.requirePermission("company.settings.manage"), api.updateCompanyMarketplaceSettings)

	company.GET("/booking-page", api.requirePermission("bookings.manage"), api.getBookingPage)
	company.GET("/booking-page/availability", api.requirePermission("bookings.manage"), api.checkBookingPageSlug)
	company.PUT("/booking-page", api.requirePermission("bookings.manage"), api.upsertBookingPage)
	company.GET("/geo/states", api.requirePermission("rates.view"), api.listGeoStates)
	company.GET("/geo/lgas", api.requirePermission("rates.view"), api.listGeoLgas)
	company.GET("/geo/zones", api.requirePermission("rates.view"), api.listGeoZones)
	company.GET("/service-zones", api.requirePermission("rates.view"), api.listProviderServiceZones)
	company.POST("/service-zones", api.requirePermission("rates.create"), api.createProviderServiceZone)
	company.DELETE("/service-zones/:id", api.requirePermission("rates.update"), api.deleteProviderServiceZone)
	company.GET("/zone-routes", api.requirePermission("rates.view"), api.listProviderZoneRoutes)
	company.POST("/zone-routes", api.requirePermission("rates.create"), api.createProviderZoneRoute)
	company.GET("/zone-routes/preview", api.requirePermission("rates.view"), api.previewProviderZoneRoute)
	company.GET("/zone-routes/branches", api.requirePermission("rates.view"), api.listZoneRouteBranches)
	company.GET("/zone-routes/:id/legs", api.requirePermission("rates.view"), api.getRouteLegs)
	company.PUT("/zone-routes/:id/legs", api.requirePermission("rates.update"), api.putRouteLegs)
	company.PUT("/zone-routes/:id", api.requirePermission("rates.update"), api.updateProviderZoneRoute)
	company.PATCH("/zone-routes/:id/status", api.requirePermission("rates.update"), api.setProviderZoneRouteStatus)
	company.DELETE("/zone-routes/:id", api.requirePermission("rates.update"), api.deleteProviderZoneRoute)

	company.GET("/item-categories", api.requirePermission("rates.view"), api.getItemCategoryPolicy)
	company.PUT("/item-categories", api.requirePermission("rates.update"), api.updateItemCategoryPolicy)

	company.GET("/branches", api.requirePermission("branches.view"), api.listBranches)
	company.POST("/branches", api.requirePermission("branches.create"), api.createBranch)
	company.GET("/branches/:id", api.requirePermission("branches.view"), api.getBranch)
	company.PATCH("/branches/:id", api.requirePermission("branches.update"), api.updateBranch)
	company.POST("/branches/:id/activate", api.requirePermission("branches.deactivate"), api.setBranchStatus)
	company.POST("/branches/:id/deactivate", api.requirePermission("branches.deactivate"), api.setBranchStatus)
	company.GET("/branches/:id/staff", api.requirePermission("branches.view"), api.listBranchStaff)
	company.PUT("/branches/:id/staff", api.requirePermission("staff.update"), api.setBranchStaff)

	company.GET("/members", api.requirePermission("staff.view"), api.listMembers)
	company.GET("/drivers", api.requirePermission("staff.view"), api.listDrivers)
	company.GET("/drivers/live", api.requirePermission("shipments.view"), api.listLiveDrivers)
	company.POST("/drivers", api.requirePermission("staff.invite"), api.createDriver)
	company.PATCH("/drivers/:id", api.requirePermission("staff.update"), api.updateDriver)
	company.PATCH("/drivers/:id/status", api.requirePermission("staff.deactivate"), api.setDriverStatus)
	company.GET("/customers", api.requirePermission("staff.view"), api.listCompanyCustomers)
	company.GET("/customers/:id/bookings", api.requirePermission("staff.view"), api.listCompanyCustomerBookings)
	company.GET("/overview", api.requirePermission("shipments.view"), api.getCompanyOverview)
	company.GET("/deliveries", api.requirePermission("shipments.view"), api.listDeliveries)
	company.POST("/deliveries", api.requirePermission("shipments.create"), api.createDelivery)
	company.GET("/requests", api.requirePermission("bookings.manage"), api.listBookingRequests)
	company.POST("/requests/:id/accept", api.requirePermission("bookings.manage"), api.acceptBookingRequest)
	company.POST("/requests/:id/quote", api.requirePermission("bookings.manage"), api.quoteBookingRequest)
	company.POST("/requests/:id/save-route", api.requirePermission("bookings.manage"), api.saveQuotedRoute)
	company.POST("/requests/:id/decline", api.requirePermission("bookings.manage"), api.declineBookingRequest)
	company.POST("/deliveries/:id/verify-delivery", api.requirePermission("shipments.update"), api.verifyDeliveryByProvider)
	company.GET("/payout-account", api.requirePermission("reports.view"), api.getPayoutAccount)
	company.GET("/payout-banks", api.requirePermission("reports.view"), api.listPayoutBanks)
	company.POST("/payout-account/lookup", api.requirePermission("company.settings.manage"), api.lookupPayoutAccount)
	company.PUT("/payout-account", api.requirePermission("company.settings.manage"), api.savePayoutAccount)
	company.GET("/analytics", api.requirePermission("reports.view"), api.providerAnalytics)
	company.GET("/settlements", api.requirePermission("reports.view"), api.providerSettlements)
	company.GET("/settlements/report", api.requirePermission("reports.view"), api.providerSettlementReport)
	company.GET("/deliveries/:id", api.requirePermission("shipments.view"), api.getDelivery)
	company.PUT("/deliveries/:id", api.requirePermission("shipments.update"), api.updateDelivery)
	company.PUT("/deliveries/:id/driver", api.requirePermission("shipments.update"), api.reassignDeliveryDriver)
	company.PATCH("/deliveries/:id/status", api.requirePermission("shipments.update"), api.updateDeliveryStatus)
	company.PATCH("/deliveries/:id/payment", api.requirePermission("shipments.update"), api.updateDeliveryPayment)
	company.GET("/deliveries/:id/timeline", api.requirePermission("shipments.view"), api.getDeliveryTimeline)
	// Partner carriers (phase 1): provider-private directory, route legs and
	// provider-managed shipment legs. Each handler checks the feature gate.
	company.GET("/partners", api.requirePermission("partners.view"), api.listPartners)
	company.POST("/partners", api.requirePermission("partners.manage"), api.createPartner)
	company.PUT("/partners/:id", api.requirePermission("partners.manage"), api.updatePartner)
	company.PATCH("/partners/:id/status", api.requirePermission("partners.manage"), api.setPartnerStatus)
	company.GET("/deliveries/:id/legs", api.requirePermission("shipments.view"), api.listDeliveryLegs)
	company.POST("/deliveries/:id/legs/:legId/status", api.requirePermission("shipments.update"), api.updateDeliveryLegStatus)
	company.POST("/deliveries/:id/legs/:legId/handover", api.requirePermission("shipments.update"), api.recordLegHandover)
	company.PATCH("/deliveries/:id/legs/:legId/operator", api.requirePermission("shipments.update"), api.updateDeliveryLegOperator)
	// Partner carriers (phase 3): optional partner link, settlement ledger,
	// leg exceptions and partner analytics. Each handler checks the gate.
	company.POST("/deliveries/:id/legs/:legId/link", api.requirePermission("partners.manage"), api.createPartnerLegLink)
	company.DELETE("/deliveries/:id/legs/:legId/link", api.requirePermission("partners.manage"), api.revokePartnerLegLink)
	company.GET("/settlements/legs", api.requirePermission("partners.view"), api.listLegSettlements)
	company.POST("/settlements/legs", api.requirePermission("partners.manage"), api.createLegSettlement)
	company.PATCH("/settlements/legs/:id", api.requirePermission("partners.manage"), api.updateLegSettlement)
	company.GET("/deliveries/:id/exceptions", api.requirePermission("partners.view"), api.listDeliveryExceptions)
	company.POST("/deliveries/:id/exceptions", api.requirePermission("partners.manage"), api.createDeliveryException)
	company.PATCH("/deliveries/:id/exceptions/:exceptionId", api.requirePermission("partners.manage"), api.resolveDeliveryException)
	company.GET("/partner-carriers/analytics", api.requirePermission("partners.view"), api.partnerAnalytics)
	company.PATCH("/members/:id", api.requirePermission("staff.update"), api.updateMember)
	company.PUT("/members/:id/branches", api.requirePermission("staff.update"), api.setMemberBranches)
	company.PATCH("/members/:id/role", api.requirePermission("staff.roles.manage"), api.updateMemberRole)
	company.DELETE("/members/:id", api.requirePermission("staff.deactivate"), api.removeMember)

	company.GET("/invitations", api.requirePermission("staff.view"), api.listInvitations)
	company.POST("/invitations", api.requirePermission("staff.invite"), api.inviteStaff)
	company.DELETE("/invitations/:id", api.requirePermission("staff.invite"), api.revokeInvitation)
	company.POST("/invitations/:id/resend", api.requirePermission("staff.invite"), api.resendInvitation)

	company.GET("/roles", api.requirePermission("staff.roles.manage"), api.listRoles)
	company.POST("/roles", api.requirePermission("staff.roles.manage"), api.createRole)
	company.PATCH("/roles/:id", api.requirePermission("staff.roles.manage"), api.updateRole)
	company.DELETE("/roles/:id", api.requirePermission("staff.roles.manage"), api.deleteRole)

	staticHandler := web.Handler()
	r.NoRoute(func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		if requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") ||
			requestPath == "/health" || strings.HasPrefix(requestPath, "/health/") {
			c.String(http.StatusNotFound, "404 page not found")
			return
		}

		staticHandler.ServeHTTP(c.Writer, c.Request)
	})

	return r
}

// ---------------------------------------------------------------------------
// DTOs
// ---------------------------------------------------------------------------

type userDTO struct {
	ID               uuid.UUID  `json:"id"`
	Email            string     `json:"email"`
	FullName         string     `json:"full_name"`
	Phone            *string    `json:"phone"`
	WhatsAppVerified bool       `json:"whatsapp_verified"`
	AccountType      string     `json:"account_type"`
	PlatformRole     *string    `json:"platform_role"`
	EmailVerified    bool       `json:"email_verified"`
	CreatedAt        time.Time  `json:"created_at"`
	LastLoginAt      *time.Time `json:"last_login_at"`
}

func toUserDTO(user db.User) userDTO {
	return userDTO{
		ID:               user.ID,
		Email:            user.Email,
		FullName:         user.FullName,
		Phone:            user.Phone,
		WhatsAppVerified: false,
		AccountType:      user.AccountType,
		PlatformRole:     user.PlatformRole,
		EmailVerified:    user.EmailVerifiedAt != nil,
		CreatedAt:        user.CreatedAt,
		LastLoginAt:      user.LastLoginAt,
	}
}

type membershipDTO struct {
	CompanyID        uuid.UUID `json:"company_id"`
	CompanyName      string    `json:"company_name"`
	Slug             string    `json:"slug"`
	Status           string    `json:"status"`
	OnboardingStatus string    `json:"onboarding_status"`
	MemberID         uuid.UUID `json:"member_id"`
	MemberStatus     string    `json:"member_status"`
	Roles            []string  `json:"roles"`
}

func toMembershipDTOs(rows []db.ListUserMembershipsRow) []membershipDTO {
	out := make([]membershipDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, membershipDTO{
			CompanyID:        row.CompanyID,
			CompanyName:      row.Name,
			Slug:             row.Slug,
			Status:           row.Status,
			OnboardingStatus: row.OnboardingStatus,
			MemberID:         row.MemberID,
			MemberStatus:     row.MemberStatus,
			Roles:            nonNilStrings(row.Roles),
		})
	}
	return out
}

type sessionDTO struct {
	User                 userDTO         `json:"user"`
	Companies            []membershipDTO `json:"companies"`
	AccessToken          string          `json:"access_token"`
	ExpiresIn            int             `json:"expires_in"`
	DevVerificationToken string          `json:"dev_verification_token,omitempty"`
}

func toSessionDTO(session service.Session) sessionDTO {
	return sessionDTO{
		User:                 toUserDTO(session.User),
		Companies:            toMembershipDTOs(session.Companies),
		AccessToken:          session.AccessToken,
		ExpiresIn:            int(time.Until(session.AccessExpiresAt).Seconds()),
		DevVerificationToken: session.DevVerificationToken,
	}
}

// ---------------------------------------------------------------------------
// Cookies and responses
// ---------------------------------------------------------------------------

func (a *API) setSessionCookies(c *gin.Context, session service.Session) {
	accessMaxAge := int(time.Until(session.AccessExpiresAt).Seconds())
	if accessMaxAge < 0 {
		accessMaxAge = 0
	}
	refreshMaxAge := int(time.Until(session.RefreshExpiresAt).Seconds())
	if refreshMaxAge < 0 {
		refreshMaxAge = 0
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     accessCookieName,
		Value:    session.AccessToken,
		Path:     "/",
		MaxAge:   accessMaxAge,
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookieName,
		Value:    session.RefreshToken,
		Path:     refreshCookiePath,
		MaxAge:   refreshMaxAge,
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *API) clearSessionCookies(c *gin.Context) {
	expired := time.Unix(0, 0)
	http.SetCookie(c.Writer, &http.Cookie{
		Name: accessCookieName, Value: "", Path: "/", MaxAge: -1,
		Expires: expired, HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name: refreshCookieName, Value: "", Path: refreshCookiePath, MaxAge: -1,
		Expires: expired, HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func (a *API) handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		fail(c, http.StatusConflict, "email_taken", "An account with this email already exists.")
	case errors.Is(err, service.ErrInvalidCredentials):
		fail(c, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.")
	case errors.Is(err, service.ErrLoginCodeInvalid):
		fail(c, http.StatusUnauthorized, "invalid_code", "That code is incorrect. Check it and try again.")
	case errors.Is(err, service.ErrLoginCodeExpired):
		fail(c, http.StatusGone, "login_code_expired", "That code has expired. Sign in again to get a new one.")
	case errors.Is(err, service.ErrLoginCodeLocked):
		fail(c, http.StatusTooManyRequests, "login_code_locked", "Too many incorrect attempts. Sign in again to get a new code.")
	case errors.Is(err, service.ErrLoginCodeCooldown):
		fail(c, http.StatusTooManyRequests, "login_code_cooldown", "A code was just sent. Wait a minute before requesting another.")
	case errors.Is(err, service.ErrLoginCodeResend):
		fail(c, http.StatusBadRequest, "login_code_resend_unsupported", "Authenticator codes are generated on your device. Use the current code.")
	case errors.Is(err, service.ErrTOTPAlreadyEnabled):
		fail(c, http.StatusConflict, "totp_enabled", "Two-factor authentication is already enabled.")
	case errors.Is(err, service.ErrTOTPNotConfigured):
		fail(c, http.StatusBadRequest, "totp_not_configured", "Start authenticator setup before entering a code.")
	case errors.Is(err, service.ErrTOTPUnavailable):
		fail(c, http.StatusForbidden, "totp_unavailable", "Two-factor authentication is only available to provider accounts.")
	case errors.Is(err, service.ErrGoogleAccountRestricted):
		fail(c, http.StatusForbidden, "google_admin_blocked", "Administrator accounts must sign in with email and password.")
	case errors.Is(err, service.ErrGoogleAccountNotFound):
		fail(c, http.StatusNotFound, "google_account_not_found", "No BOL account is linked to that Google email.")
	case errors.Is(err, service.ErrGoogleAccountConflict):
		fail(c, http.StatusConflict, "google_account_conflict", "That Google account is already linked to another BOL account.")
	case errors.Is(err, service.ErrCompanySetupNotAllowed):
		fail(c, http.StatusForbidden, "company_setup_not_allowed", "Only provider accounts can set up a company.")
	case errors.Is(err, service.ErrCompanyAlreadyExists):
		fail(c, http.StatusConflict, "company_already_exists", "This account already belongs to a company.")
	case errors.Is(err, service.ErrInvalidRefresh):
		a.clearSessionCookies(c)
		fail(c, http.StatusUnauthorized, "invalid_refresh", "Your session has expired. Please sign in again.")
	case errors.Is(err, service.ErrInvalidToken):
		fail(c, http.StatusBadRequest, "invalid_token", "This link is invalid or has expired.")
	case errors.Is(err, service.ErrUserSuspended):
		fail(c, http.StatusForbidden, "account_suspended", "This account is suspended.")
	case errors.Is(err, service.ErrInvalidInvitation):
		fail(c, http.StatusGone, "invitation_invalid", "This invitation is invalid, expired or has already been used.")
	case errors.Is(err, service.ErrInvitationNeedsLogin):
		fail(c, http.StatusConflict, "sign_in_required", "Sign in to the invited account to accept this invitation.")
	case errors.Is(err, service.ErrInvitationEmailMismatch):
		fail(c, http.StatusForbidden, "invitation_email_mismatch", "This invitation was sent to a different email address.")
	case errors.Is(err, service.ErrInvalidInvitationBranch):
		fail(c, http.StatusConflict, "invitation_branch_invalid", "A branch on this invitation is no longer available.")
	case errors.Is(err, service.ErrWhatsAppUnavailable):
		fail(c, http.StatusServiceUnavailable, "whatsapp_unavailable", "WhatsApp verification is not configured. Please try again later.")
	case errors.Is(err, service.ErrPhoneInvalid):
		fail(c, http.StatusUnprocessableEntity, "phone_invalid", "Use an international phone number, such as +2348012345678.")
	case errors.Is(err, service.ErrPhoneCodeCooldown):
		fail(c, http.StatusTooManyRequests, "whatsapp_code_cooldown", "Wait one minute before requesting another code.")
	case errors.Is(err, service.ErrPhoneRateLimited):
		fail(c, http.StatusTooManyRequests, "whatsapp_code_rate_limited", "Too many codes were requested. Try again in an hour.")
	case errors.Is(err, service.ErrPhoneCodeInvalid):
		fail(c, http.StatusBadRequest, "whatsapp_code_invalid", "That WhatsApp verification code is incorrect.")
	case errors.Is(err, service.ErrPhoneCodeExpired):
		fail(c, http.StatusGone, "whatsapp_code_expired", "That WhatsApp verification code has expired. Request a new one.")
	case errors.Is(err, service.ErrInvalidPlatformRole):
		fail(c, http.StatusBadRequest, "invalid_platform_role", "Choose the admin or support role.")
	default:
		a.log.Error("request failed", "error", err, "path", c.FullPath())
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
	}
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func (a *API) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	status := http.StatusOK
	dbStatus := "up"
	redisStatus := "disabled"

	if err := a.svc.DB.Ping(ctx); err != nil {
		dbStatus = "down"
		status = http.StatusServiceUnavailable
	}
	if a.svc.Redis != nil {
		redisStatus = "up"
		if err := a.svc.Redis.Ping(ctx).Err(); err != nil {
			redisStatus = "down"
		}
	}

	c.JSON(status, gin.H{
		"status":   map[bool]string{true: "ok", false: "degraded"}[status == http.StatusOK],
		"database": dbStatus,
		"redis":    redisStatus,
	})
}
