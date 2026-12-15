package pirri

import (
	//	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/vacovsky/pirrigo/data"
	"github.com/vacovsky/pirrigo/logging"
	"github.com/vacovsky/pirrigo/weather"
	"go.uber.org/zap"
)

// StationSchedule describes a scheduled activation for a Station
type StationSchedule struct {
	ID        int       `sql:"AUTO_INCREMENT" gorm:"primary_key"`
	StartDate time.Time `sql:"DEFAULT:current_timestamp" gorm:"not null"`
	EndDate   time.Time `sql:"DEFAULT:'2025-01-01 00:00:00'" gorm:"not null"`
	Sunday    bool      `sql:"DEFAULT:false" gorm:"not null"`
	Monday    bool      `sql:"DEFAULT:false" gorm:"not null"`
	Tuesday   bool      `sql:"DEFAULT:false" gorm:"not null"`
	Wednesday bool      `sql:"DEFAULT:false" gorm:"not null"`
	Thursday  bool      `sql:"DEFAULT:false" gorm:"not null"`
	Friday    bool      `sql:"DEFAULT:false" gorm:"not null"`
	Saturday  bool      `sql:"DEFAULT:false" gorm:"not null"`
	StationID int       `gorm:"not null"`
	StartTime int       `gorm:"not null"`
	Duration  int       `sql:"DEFAULT:0" gorm:"not null"`
	Repeating bool      `sql:"DEFAULT:false" gorm:"not null"`
}

func checkForTasks() {

	scheds := []StationSchedule{}
	nowTime := time.Now()

	dbType := os.Getenv("PIRRIGO_DB_TYPE")
	if dbType == "" {
		dbType = "sqlite"
	}
	var nowString string
	// ponytail: sqlite3 is the driver name GormHelper registers; both spellings mean sqlite
	if dbType != "sqlite" && dbType != "sqlite3" {
		nowString = "NOW()"
	} else {
		nowString = "date('now')"
	}
	// sqlFilter = fmt.Sprintf("(start_date <= NOW() AND end_date > NOW()) AND %s=true AND start_time=%s",
	// ponytail: substr(...,1,10) normalizes to YYYY-MM-DD so the text comparison
	// works across stored formats (bare, "+0000 UTC", ISO) and same-day starts
	// aren't excluded by the prefix rule. date('now') is UTC — matches display filter.
	sqlFilter := fmt.Sprintf("(substr(start_date,1,10) <= %s AND substr(end_date,1,10) > %s) AND %s = 1 AND start_time = %s",
		nowString,
		nowString,
		nowTime.Weekday(),
		fmt.Sprintf("%02d%02d",
			nowTime.Hour(),
			nowTime.Minute()))
	data.Service().DB.Where(sqlFilter).Find(&scheds)
	sendFoundScheduleItems(scheds)
}

func StartTaskMonitor() {
	defer WG.Done()
	logging.Service().LogEvent(`Starting monitoring at interval`,
		zap.Int("interval", 59))
	for {
		checkForTasks()
		time.Sleep(time.Duration(59) * time.Second)
	}
}

func sendFoundScheduleItems(items []StationSchedule) {
	// seasonal snooze: user-paused watering until a date (Settings tab). Checked
	// first — local, intentional, no network call. Manual runs are not gated.
	var meta Metadata
	if data.Service().DB.First(&meta).Error == nil && snoozeActive(meta.SnoozeUntil, time.Now()) {
		if len(items) > 0 {
			logging.Service().LogEvent("Skipping scheduled watering — seasonal snooze",
				zap.String("until", meta.SnoozeUntil),
				zap.Int("schedules", len(items)))
		}
		return
	}
	// rain-skip: check the yard's Tempest station once per batch, before any zone runs.
	// Fail-open — if the weather source is down, watering proceeds normally.
	if rs := weather.Service().RainSkip(); rs.Skip {
		logging.Service().LogEvent("Skipping scheduled watering — rain",
			zap.String("reason", rs.Reason),
			zap.Int("schedules", len(items)))
		return
	}
	for i := range items {
		task := Task{StationSchedule: items[i]}
		err := data.Service().DB.Where(Station{ID: task.StationSchedule.StationID}).Find(&task.Station).Error
		if err != nil {
			logging.Service().LogError("Failed to find station for schedule", zap.Int("scheduleID", items[i].ID), zap.Error(err))
			continue
		}
		task.send()
	}
}
