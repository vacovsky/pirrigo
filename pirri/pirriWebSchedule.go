package pirri

import (
	"encoding/json"
	"io"
	"net/http"

	//	"strconv"

	"github.com/vacovsky/pirrigo/data"
	"github.com/vacovsky/pirrigo/logging"
	"go.uber.org/zap"
)

func stationScheduleAllWeb(rw http.ResponseWriter, req *http.Request) {
	stationSchedules := []StationSchedule{}
	// date-only substr comparison: format-agnostic (see checkForTasks) and matches the scheduler's activity window
	data.Service().DB.Where("substr(end_date,1,10) > date('now') AND substr(start_date,1,10) <= date('now')").Order("start_date ASC").Find(&stationSchedules)
	blob, err := json.Marshal(&stationSchedules)
	if err != nil {
		logging.Service().LogError("Unable to retrieve station schedules via web interface.", zap.String("error", err.Error()))
	}
	io.WriteString(rw, "{ \"stationSchedules\": "+string(blob)+"}")
}

func stationScheduleEditWeb(rw http.ResponseWriter, req *http.Request) {
	var scheduleItem StationSchedule
	err := json.NewDecoder(req.Body).Decode(&scheduleItem)

	if err != nil {
		logging.Service().LogError("Problem while attempting to decode request body into a station schedule.", zap.String("error", err.Error()))
		http.Error(rw, "Invalid request body", http.StatusBadRequest)
		return
	}

	if data.Service().DB.NewRecord(&scheduleItem) {
		data.Service().DB.Create(&scheduleItem)
	} else {
		data.Service().DB.Save(&scheduleItem)
	}
	stationScheduleAllWeb(rw, req)
}

func stationScheduleDeleteWeb(rw http.ResponseWriter, req *http.Request) {
	var scheduleItem StationSchedule
	err := json.NewDecoder(req.Body).Decode(&scheduleItem)
	if err != nil {
		logging.Service().LogError("Problem while attempting to decode request body into a station schedule.", zap.String("error", err.Error()))
		http.Error(rw, "Invalid request body", http.StatusBadRequest)
		return
	}
	data.Service().DB.Delete(&scheduleItem, scheduleItem.ID)
	stationScheduleAllWeb(rw, req)
}
