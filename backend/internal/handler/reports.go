package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"panda-land/internal/middleware"
	"panda-land/internal/service"
)

// correctionRequest is the JSON body of POST /api/corrections. money_mad is optional (0).
type correctionRequest struct {
	Number    int64  `json:"number"`
	Points    int64  `json:"points"`
	MoneyMAD  int64  `json:"money_mad"`
	RequestID string `json:"request_id"`
}

// AddCorrection handles POST /api/corrections. Admin only.
func AddCorrection(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, _ := middleware.UserFrom(r.Context())

		var body correctionRequest
		json.NewDecoder(r.Body).Decode(&body)

		correction := service.Correction{
			Number: body.Number, Points: body.Points, MoneyMAD: body.MoneyMAD, RequestID: body.RequestID,
		}
		balance, err := service.AddCorrection(r.Context(), conn, admin.ID, correction)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "number": body.Number, "balance": balance})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrRequestIDAlreadyUsed):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrNegativeBalance):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error(), "balance": balance})
		default:
			log.Println("correction:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// DayReport handles GET /api/reports/day?date=YYYY-MM-DD. Admin only.
func DayReport(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report, err := service.DayReportFor(conn, r.URL.Query().Get("date"), time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, dayReportJSON(report))
		case errors.Is(err, service.ErrBadDate):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("day report:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// dayReportJSON builds the 200 answer of the day report.
func dayReportJSON(report service.DayReport) map[string]any {
	staff := []map[string]any{}
	for _, s := range report.ByStaff {
		staff = append(staff, map[string]any{"username": s.Username, "money": s.Money, "rows": s.Rows})
	}
	return map[string]any{
		"ok":            true,
		"date":          report.Date,
		"money_total":   report.MoneyTotal,
		"money_by_type": report.MoneyByType,
		"points_spent":  report.PointsSpent,
		"bonus_given":   report.BonusGiven,
		"by_staff":      staff,
		"rows":          report.Rows,
	}
}
