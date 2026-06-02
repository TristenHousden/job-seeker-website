package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	cardExpiryRe = regexp.MustCompile(`^(0[1-9]|1[0-2])\/\d{2}$`)
	cvcRe        = regexp.MustCompile(`^\d{3,4}$`)
)

func membershipStatusResponse(isPremium bool, premiumExpiresAt *time.Time) api.MembershipStatusResponse {
	status := api.MembershipTier(api.Free)
	if isPremium {
		status = api.MembershipTier(api.Member)
	}
	return api.MembershipStatusResponse{
		PremiumExpiresAt: premiumExpiresAt,
		Status:           &status,
	}
}

func validateMockPayment(req api.MembershipUpgradeRequest) error {
	if strings.TrimSpace(req.CardName) == "" {
		return fmt.Errorf("cardName is required")
	}

	cardNumber := strings.ReplaceAll(req.CardNumber, " ", "")
	if cardNumber == "" {
		return fmt.Errorf("cardNumber is required")
	}
	for _, r := range cardNumber {
		if r < '0' || r > '9' {
			return fmt.Errorf("cardNumber must contain only digits")
		}
	}
	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return fmt.Errorf("cardNumber length is invalid")
	}

	if !cardExpiryRe.MatchString(req.CardExpiry) {
		return fmt.Errorf("cardExpiry must be in MM/YY format")
	}
	// Basic expiry check: expire at end of the specified month.
	expMonthStr, expYearStr := req.CardExpiry[0:2], req.CardExpiry[3:5]
	expMonth := int(expMonthStr[0]-'0')*10 + int(expMonthStr[1]-'0')
	expYear := 2000 + int(expYearStr[0]-'0')*10 + int(expYearStr[1]-'0')
	expiryEnd := time.Date(expYear, time.Month(expMonth)+1, 1, 0, 0, 0, 0, time.UTC).Add(-time.Nanosecond)
	if expiryEnd.Before(time.Now().UTC()) {
		return fmt.Errorf("cardExpiry is expired")
	}

	cardCvc := strings.TrimSpace(req.CardCvc)
	if !cvcRe.MatchString(cardCvc) {
		return fmt.Errorf("cardCvc must be 3-4 digits")
	}

	return nil
}

func (h *Server) GetMembership(c *gin.Context) {
	uid, ok := auth.UserID(c)
	if !ok {
		httputil.Unauthorized(c, "")
		return
	}
	userID, err := uuid.Parse(uid)
	if err != nil {
		httputil.Unauthorized(c, "")
		return
	}

	isPremium, expiresAt, err := h.store.PremiumActive(c.Request.Context(), userID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	c.JSON(http.StatusOK, membershipStatusResponse(isPremium, expiresAt))
}

func (h *Server) PostMembershipUpgrade(c *gin.Context) {
	uid, ok := auth.UserID(c)
	if !ok {
		httputil.Unauthorized(c, "")
		return
	}
	userID, err := uuid.Parse(uid)
	if err != nil {
		httputil.Unauthorized(c, "")
		return
	}

	var req api.MembershipUpgradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	if err := validateMockPayment(req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}

	expiresAt := time.Now().UTC().AddDate(0, 1, 0)
	if err := h.store.ActivatePremium(c.Request.Context(), userID, expiresAt); err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	// Return the post-upgrade state.
	isPremium, premiumExpiresAt, err := h.store.PremiumActive(c.Request.Context(), userID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, membershipStatusResponse(isPremium, premiumExpiresAt))
}

func (h *Server) PostMembershipCancel(c *gin.Context) {
	uid, ok := auth.UserID(c)
	if !ok {
		httputil.Unauthorized(c, "")
		return
	}
	userID, err := uuid.Parse(uid)
	if err != nil {
		httputil.Unauthorized(c, "")
		return
	}

	if err := h.store.CancelPremium(c.Request.Context(), userID); err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	c.JSON(http.StatusOK, membershipStatusResponse(false, nil))
}
