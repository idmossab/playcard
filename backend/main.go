package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"panda-land/db"
	"panda-land/internal/handler"
	"panda-land/internal/middleware"
	"panda-land/internal/service"
	"panda-land/internal/tokens"
	"panda-land/web"
)

func main() {
	conn, err := db.Open("panda.db")
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer conn.Close()
	log.Println("database ready")

	if err := service.EnsureFirstAdmin(conn, os.Getenv("PANDA_ADMIN_PASSWORD")); err != nil {
		log.Fatal("first admin: ", err)
	}
	tokenStore := tokens.NewStore()

	mux := http.NewServeMux()

	// Staff (admin, cashier): login token in "Authorization: Bearer <token>".
	mux.Handle("POST /api/login", handler.Login(conn, tokenStore))
	mux.Handle("POST /api/logout", middleware.StaffAuth(tokenStore, handler.Logout(tokenStore)))
	mux.Handle("GET /api/me", middleware.StaffAuth(tokenStore, http.HandlerFunc(handler.Me)))
	mux.Handle("POST /api/me/password", middleware.StaffAuth(tokenStore, handler.ChangeMyPassword(conn, tokenStore)))

	// Cashier screen: staff token, role cashier or admin.
	cashier := func(h http.Handler) http.Handler {
		return middleware.StaffAuth(tokenStore, middleware.RequireRole(h, "cashier", "admin"))
	}
	mux.Handle("POST /api/cards", cashier(handler.SellCard(conn)))
	mux.Handle("POST /api/cards/replace", cashier(handler.ReplaceCard(conn)))
	mux.Handle("POST /api/cards/lookup", cashier(handler.LookupCards(conn)))
	mux.Handle("POST /api/topups", cashier(handler.TopUp(conn)))
	mux.Handle("POST /api/extensions", cashier(handler.ExtendSession(conn)))
	mux.Handle("POST /api/zone/close-session", cashier(handler.CloseSession(conn)))

	// Admin only: staff token, role admin.
	admin := func(h http.Handler) http.Handler {
		return middleware.StaffAuth(tokenStore, middleware.RequireRole(h, "admin"))
	}
	mux.Handle("POST /api/cards/block", admin(handler.CardStatus(conn, "blocked")))
	mux.Handle("POST /api/cards/unblock", admin(handler.CardStatus(conn, "active")))
	mux.Handle("POST /api/users", admin(handler.CreateUser(conn)))
	mux.Handle("GET /api/users", admin(handler.ListUsers(conn)))
	mux.Handle("POST /api/users/password", admin(handler.ResetPassword(conn, tokenStore)))
	mux.Handle("GET /api/settings", admin(handler.GetSettings(conn)))
	mux.Handle("PUT /api/settings", admin(handler.UpdateSettings(conn)))
	mux.Handle("GET /api/devices", admin(handler.ListDevices(conn)))
	mux.Handle("POST /api/devices", admin(handler.CreateDevice(conn)))
	mux.Handle("POST /api/devices/update", admin(handler.UpdateDevice(conn)))
	mux.Handle("POST /api/devices/new-key", admin(handler.NewDeviceKey(conn)))
	mux.Handle("POST /api/corrections", admin(handler.AddCorrection(conn)))
	mux.Handle("GET /api/reports/day", admin(handler.DayReport(conn)))

	// Devices: key in "X-Device-Key".
	mux.Handle("GET /api/device/me", middleware.DeviceAuth(conn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": d.ID, "name": d.Name, "kind": d.Kind})
	})))
	mux.Handle("POST /api/machine/tap", middleware.DeviceAuth(conn, handler.MachineTap(conn)))
	mux.Handle("POST /api/zone/card", middleware.DeviceAuth(conn, handler.ZoneCard(conn)))
	mux.Handle("POST /api/zone/enter", middleware.DeviceAuth(conn, handler.ZoneEnter(conn)))
	mux.Handle("POST /api/zone/exit", middleware.DeviceAuth(conn, handler.ZoneExit(conn)))
	mux.Handle("POST /api/cinema/tap", middleware.DeviceAuth(conn, handler.CinemaTap(conn)))
	mux.Handle("GET /api/tv", middleware.DeviceAuth(conn, handler.TV(conn)))

	// Any other /api/... address: a JSON 404, never the React page.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"ok":false,"error":"not_found"}`))
	})
	// Everything else: the React app (web/dist).
	mux.Handle("/", web.Handler())

	backupDir := os.Getenv("PANDA_BACKUP_DIR")
	if backupDir == "" {
		backupDir = "backups"
	}
	go runJobsEveryMinute(conn, backupDir)

	log.Println("server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", mux))
}

// runJobsEveryMinute runs in its own goroutine, next to the web server, forever.
// The ticker sends the current time on ticker.C once a minute; the loop waits for it.
func runJobsEveryMinute(conn *sql.DB, backupDir string) {
	ticker := time.NewTicker(time.Minute)
	for now := range ticker.C {
		runJobsOnce(conn, now, backupDir)
	}
}

// runJobsOnce does the background work for one minute. Errors are only logged:
// log.Fatal here would stop the whole server, not just this job.
func runJobsOnce(conn *sql.DB, now time.Time, backupDir string) {
	closed, err := service.CloseSessionsIfHallClosed(conn, now)
	if err != nil {
		log.Println("auto-close:", err)
	} else if closed > 0 {
		log.Println("auto-close: closed", closed, "sessions")
	}

	file, err := service.DailyBackup(conn, now, backupDir)
	if err != nil {
		log.Println("backup:", err)
	} else if file != "" {
		log.Println("backup: saved", file)
	}
}
