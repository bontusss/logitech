package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/notifications"
)

func (a *API) listNotifications(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	limit := 30
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	ctx := c.Request.Context()
	items, err := a.svc.Notifications.List(ctx, user.ID, limit)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	unread, err := a.svc.Notifications.UnreadCount(ctx, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications": items, "unread_count": unread})
}

func (a *API) notificationUnreadCount(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	unread, err := a.svc.Notifications.UnreadCount(c.Request.Context(), user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread_count": unread})
}

func (a *API) markNotificationRead(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		ID string `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_notification", "Choose a notification to mark as read.")
		return
	}
	id, err := uuid.Parse(strings.TrimSpace(req.ID))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_notification", "That notification id is invalid.")
		return
	}
	found, err := a.svc.Notifications.MarkRead(c.Request.Context(), user.ID, id)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if !found {
		fail(c, http.StatusNotFound, "not_found", "That notification was not found.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"read": true})
}

func (a *API) markAllNotificationsRead(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	if err := a.svc.Notifications.MarkAllRead(c.Request.Context(), user.ID); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"read": true})
}

func (a *API) notificationPreferences(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	preferences, err := a.svc.Notifications.Preferences(c.Request.Context(), user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"preferences": preferences})
}

func (a *API) updateNotificationPreferences(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		InApp      *bool `json:"in_app"`
		Push       *bool `json:"push"`
		Email      *bool `json:"email"`
		WhatsApp   *bool `json:"whatsapp"`
		Bookings   *bool `json:"bookings"`
		Deliveries *bool `json:"deliveries"`
		Support    *bool `json:"support"`
		Account    *bool `json:"account"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_preferences", "Choose which channels you want to use.")
		return
	}

	ctx := c.Request.Context()
	preferences, err := a.svc.Notifications.Preferences(ctx, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if req.InApp != nil {
		preferences.InApp = *req.InApp
	}
	if req.Push != nil {
		preferences.Push = *req.Push
	}
	if req.Email != nil {
		preferences.Email = *req.Email
	}
	if req.WhatsApp != nil {
		preferences.WhatsApp = *req.WhatsApp
	}
	if req.Bookings != nil {
		preferences.Bookings = *req.Bookings
	}
	if req.Deliveries != nil {
		preferences.Deliveries = *req.Deliveries
	}
	if req.Support != nil {
		preferences.Support = *req.Support
	}
	if req.Account != nil {
		preferences.Account = *req.Account
	}
	if err := a.svc.Notifications.SavePreferences(ctx, user.ID, preferences); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"preferences": preferences})
}

// notificationPushConfig reports whether Web Push is configured and exposes
// the public VAPID key the browser needs to subscribe.
func (a *API) notificationPushConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"enabled":    a.svc.Notifications.PushEnabled(),
		"public_key": a.svc.Notifications.VAPIDPublicKey,
	})
}

func (a *API) subscribePushNotifications(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	if !a.svc.Notifications.PushEnabled() {
		fail(c, http.StatusServiceUnavailable, "push_unavailable", "Browser notifications are not configured.")
		return
	}
	var req struct {
		Endpoint string `json:"endpoint" binding:"required,max=2000"`
		Keys     struct {
			P256DH string `json:"p256dh" binding:"required,max=500"`
			Auth   string `json:"auth" binding:"required,max=500"`
		} `json:"keys"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_subscription", "That push subscription is invalid.")
		return
	}
	subscription := notifications.Subscription{
		Endpoint: req.Endpoint,
		P256DH:   req.Keys.P256DH,
		Auth:     req.Keys.Auth,
	}
	if err := a.svc.Notifications.SaveSubscription(c.Request.Context(), user.ID, subscription, c.Request.UserAgent()); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"subscribed": true})
}

func (a *API) unsubscribePushNotifications(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		Endpoint string `json:"endpoint" binding:"required,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_subscription", "That push subscription is invalid.")
		return
	}
	if err := a.svc.Notifications.DeleteSubscription(c.Request.Context(), user.ID, req.Endpoint); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"subscribed": false})
}
