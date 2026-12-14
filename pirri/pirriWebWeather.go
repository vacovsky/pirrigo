package pirri

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/vacovsky/pirrigo/logging"
	"github.com/vacovsky/pirrigo/weather"

	"go.uber.org/zap"
)

func weatherCurrentWeb(rw http.ResponseWriter, req *http.Request) {
	w := weather.Service().Current()
	blob, err := json.Marshal(w)
	if err != nil {
		logging.Service().LogError("Unable to get current weather.",
			zap.String("error", err.Error()))
	}
	io.WriteString(rw, "{ \"weather\": "+string(blob)+"}")
}

func weatherRainWeb(rw http.ResponseWriter, req *http.Request) {
	rs := weather.Service().RainSkip()
	blob, err := json.Marshal(rs)
	if err != nil {
		logging.Service().LogError("Unable to marshal rain status.",
			zap.String("error", err.Error()))
		return
	}
	rw.Header().Set("Content-Type", "application/json")
	io.WriteString(rw, string(blob))
}
