package handlers

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/tools/security"

	"texting-dojo/internal/config"

	"github.com/pocketbase/pocketbase/core"
)

const paymentWebhookSignatureHeader = "X-Webhook-Signature"

type paymentWebhookPayload struct {
	CustomerEmail string `json:"customer_email"`
	CustomerName  string `json:"customer_name"`
	CourseSlug    string `json:"course_slug"`
}

func paymentWebhookHandler(app core.App, cfg config.Config) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if cfg.Payment.WebhookSecret == "" {
			app.Logger().Error("Payment webhook rejected: payment.webhook_secret is not configured")
			return e.JSON(http.StatusServiceUnavailable, map[string]string{"error": "payment webhook is not configured"})
		}

		signature := e.Request.Header.Get(paymentWebhookSignatureHeader)
		if signature == "" || subtle.ConstantTimeCompare([]byte(signature), []byte(cfg.Payment.WebhookSecret)) != 1 {
			app.Logger().Warn("Payment webhook rejected: invalid signature")
			return e.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		}

		var payload paymentWebhookPayload
		if err := json.NewDecoder(e.Request.Body).Decode(&payload); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		}
		payload.CustomerEmail = strings.ToLower(strings.TrimSpace(payload.CustomerEmail))
		payload.CourseSlug = strings.TrimSpace(payload.CourseSlug)
		if payload.CustomerEmail == "" || payload.CourseSlug == "" {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "customer_email and course_slug are required"})
		}

		err := app.RunInTransaction(func(txApp core.App) error {
			course, err := txApp.FindFirstRecordByFilter(
				"courses",
				"slug = {:slug} && status = 'active'",
				map[string]any{"slug": payload.CourseSlug},
			)
			if err != nil {
				return err
			}

			user, err := txApp.FindAuthRecordByEmail("users", payload.CustomerEmail)
			if err != nil {
				userCol, colErr := txApp.FindCollectionByNameOrId("users")
				if colErr != nil {
					return colErr
				}
				user = core.NewRecord(userCol)
				user.Set("email", payload.CustomerEmail)
				if payload.CustomerName != "" {
					user.Set("name", payload.CustomerName)
				}
				user.Set("password", security.RandomString(16))
				user.Set("verified", true)
				if saveErr := txApp.Save(user); saveErr != nil {
					return saveErr
				}
			}

			enrollment, enrollErr := txApp.FindFirstRecordByFilter(
				"user_enrollments",
				"user = {:userId} && course = {:courseId}",
				map[string]any{"userId": user.Id, "courseId": course.Id},
			)
			if enrollErr != nil {
				enrollCol, colErr := txApp.FindCollectionByNameOrId("user_enrollments")
				if colErr != nil {
					return colErr
				}
				enrollment = core.NewRecord(enrollCol)
				enrollment.Set("user", user.Id)
				enrollment.Set("course", course.Id)
			}
			enrollment.Set("status", "active")
			enrollment.Set("enrolled_at", time.Now().UTC().Format(time.RFC3339))
			return txApp.Save(enrollment)
		})
		if err != nil {
			app.Logger().Error("Payment webhook failed", "error", err, "courseSlug", payload.CourseSlug)
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "could not process enrollment"})
		}

		app.Logger().Info("Payment webhook processed", "email", payload.CustomerEmail, "courseSlug", payload.CourseSlug)
		return e.JSON(http.StatusOK, map[string]string{"status": "success"})
	}
}
