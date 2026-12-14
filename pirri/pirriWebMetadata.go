package pirri

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/vacovsky/pirrigo/data"
	"github.com/vacovsky/pirrigo/logging"
	"go.uber.org/zap"
)

func metadataWeb(rw http.ResponseWriter, req *http.Request) {
	result := `{`

	result += `}`

	io.WriteString(rw, result)
}

// snoozeGetWeb reports the seasonal snooze state: {"snoozeUntil":"2027-03-01","snoozed":true}
func snoozeGetWeb(rw http.ResponseWriter, req *http.Request) {
	var meta Metadata
	data.Service().DB.First(&meta)
	blob, _ := json.Marshal(map[string]interface{}{
		"snoozeUntil": meta.SnoozeUntil,
		"snoozed":     snoozeActive(meta.SnoozeUntil, time.Now()),
	})
	rw.Header().Set("Content-Type", "application/json")
	io.WriteString(rw, string(blob))
}

// snoozeSetWeb sets or clears the snooze. Body: {"snoozeUntil":"YYYY-MM-DD"} — empty clears.
func snoozeSetWeb(rw http.ResponseWriter, req *http.Request) {
	var body struct {
		SnoozeUntil string `json:"snoozeUntil"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		logging.Service().LogError("Problem decoding snooze request body.", zap.String("error", err.Error()))
		http.Error(rw, "Invalid request body", http.StatusBadRequest)
		return
	}
	if body.SnoozeUntil != "" {
		if _, err := time.Parse("2006-01-02", body.SnoozeUntil); err != nil {
			http.Error(rw, "snoozeUntil must be a date (YYYY-MM-DD)", http.StatusBadRequest)
			return
		}
	}

	// ponytail: metadata has no primary key, so read-modify-write with the
	// codebase's proven First/Exec-UPDATE/Create trio instead of Save().
	var meta Metadata
	found := data.Service().DB.First(&meta).Error == nil
	meta.SnoozeUntil = body.SnoozeUntil
	if found {
		data.Service().DB.Exec("UPDATE metadata SET snooze_until = ?", meta.SnoozeUntil)
	} else {
		data.Service().DB.Create(&meta)
	}

	if body.SnoozeUntil == "" {
		logging.Service().LogEvent("Seasonal snooze cleared")
	} else {
		logging.Service().LogEvent("Seasonal snooze set", zap.String("until", meta.SnoozeUntil))
	}
	snoozeGetWeb(rw, req)
}
