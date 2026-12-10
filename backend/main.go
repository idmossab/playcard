package main

import (
	"encoding/json"
	"log"
	"net/http"

	"panda-land/db"
	"panda-land/internal/handler"
	"panda-land/internal/middleware"
)

func main() {
	conn, err := db.Open("panda.db")
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer conn.Close()
	log.Println("database ready")

	mux := http.NewServeMux()
	mux.Handle("GET /api/device/me", middleware.DeviceAuth(conn, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": d.ID, "name": d.Name, "kind": d.Kind})
	})))
	mux.Handle("POST /api/machine/tap", middleware.DeviceAuth(conn, handler.MachineTap(conn)))
	mux.Handle("POST /api/cards", middleware.DeviceAuth(conn, handler.SellCard(conn)))
	mux.Handle("POST /api/cards/replace", middleware.DeviceAuth(conn, handler.ReplaceCard(conn)))
	mux.Handle("POST /api/cards/lookup", middleware.DeviceAuth(conn, handler.LookupCards(conn)))
	mux.Handle("POST /api/topups", middleware.DeviceAuth(conn, handler.TopUp(conn)))
	mux.Handle("POST /api/zone/card", middleware.DeviceAuth(conn, handler.ZoneCard(conn)))
	mux.Handle("POST /api/zone/enter", middleware.DeviceAuth(conn, handler.ZoneEnter(conn)))
	mux.Handle("POST /api/zone/exit", middleware.DeviceAuth(conn, handler.ZoneExit(conn)))
	mux.Handle("POST /api/cinema/tap", middleware.DeviceAuth(conn, handler.CinemaTap(conn)))
	mux.Handle("POST /api/extensions", middleware.DeviceAuth(conn, handler.ExtendSession(conn)))
	mux.Handle("GET /api/tv", middleware.DeviceAuth(conn, handler.TV(conn)))

	log.Println("server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", mux))
}
