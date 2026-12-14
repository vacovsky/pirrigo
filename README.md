# PirriGo
Irrigation and garden management application, in Go and Angular 13.  Based on <a href="https://github.com/vacoj/pirri">Pirri</a>.

## Screenshots

### Zones

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/zones.png"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/zones.JPG" alt="Stations" height="500"></a>

### Calendar

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/calendar.JPG"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/calendar.JPG" alt="Calendar"  height="500"></a>

### Station Scheduler

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/scheduler.JPG"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/scheduler.JPG" alt="Scheduler"  height="500"></a>

### History of Activity

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/history.JPG"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/history.JPG" alt="History" height="500"></a>

### Charted Run Stats

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/analytics.JPG"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/newui/analytics.JPG" alt="Run Stats" height="500"></a>


### Hardware

<a href="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/hardware.jpg"><img src="https://raw.githubusercontent.com/vacoj/pirrigo/master/screenshots/hardware.jpg" alt="Hardware" height="500"></a>

## Features
- Activate irrigation zones on a schedule, or manually
- Track total seconds spent watering by zone, day of the week, and other metrics
- Estimate monthly costs to operate your irrigation system
- Using WeatherUnderground, leverage current weather data to automatically regulate watering (increase in heat waves, reduce when rain will do the job for you)

## Demo Mode

Want to poke around the UI without wiring up GPIOs?

```bash
./run-demo.sh
```

Starts the server on http://localhost:8090 with `PIRRIGO_SIMULATE_GPIO=true` and a bundled demo database (`pirrigo_demo_data.sqlite` — six zones, years of fake watering history). Nothing touches real hardware. Point `PIRRIGO_BIN` at a different binary if needed (e.g. `PIRRIGO_BIN=./pirrigo-arm7`).

Real use is unchanged — run the binary however you always do. The demo script only sets env vars:

| Variable | Demo value | Real use |
|---|---|---|
| `PIRRIGO_SIMULATE_GPIO` | `true` | unset / `false` (real GPIO) |
| `PIRRIGO_DB_PATH` | `./pirrigo_demo_data.sqlite` | your production DB |
| `PIRRIGO_WEB_PORT` | `8090` | whatever you use |

## Rain Skip (Tempest via Home Assistant)

When configured, PirriGo checks your yard's WeatherFlow Tempest station through the local Home Assistant API (LAN-only, no cloud) before each scheduled-watering batch, and skips when:

- it's raining now (intensity ≥ 0.02 in/hr), or
- the station's recent precip total ≥ threshold (default 0.05 in)

**Fail-open by design:** no token, unreachable HA, or stale data (>30 min) → watering proceeds normally. Irrigation never silently stops because a weather source is down.

| Variable | Default | Purpose |
|---|---|---|
| `PIRRIGO_HA_TOKEN` | *(empty — feature off)* | HA long-lived access token; required |
| `PIRRIGO_HA_URL` | `http://192.168.86.26:8123` | Home Assistant URL |
| `PIRRIGO_TEMPEST_SENSOR` | `st_00213436` | station sensor prefix |
| `PIRRIGO_RAIN_SKIP_IN` | `0.05` | skip threshold, inches of precip |

See the live decision: `curl http://<host>:8090/weather/rain`. Every skip is logged as "Skipping scheduled watering — rain". On the Pi, add `PIRRIGO_HA_TOKEN` to your systemd unit (`Environment=` or `EnvironmentFile=`) — nothing else changes.

## Setup

### Clone repository to your Pi

```bash
git clone https://github.com/vacoj/pirrigo.git
```

### Installing Go in Raspbian

```bash
wget https://storage.googleapis.com/golang/go1.7.linux-armv6l.tar.gz
sudo tar -C /usr/local -xzf go1.7.linux-armv6l.tar.gz
export PATH=/usr/local/go/bin:$PATH
```

### Install required Go packages

```bash
go get "github.com/davecgh/go-spew/spew"
go get "github.com/jinzhu/gorm"
go get "github.com/jinzhu/gorm/dialects/mysql"
go get "github.com/newrelic/go-agent"
go get "github.com/stianeikeland/go-rpio"
go get "github.com/streadway/amqp"
go get "go.uber.org/zap"
```

### Install javascript libraries for web

```bash
cd pirrigo/src/pirri-spa
npm install
```

### Setting up SQL for testing

```bash
This application no longer supports MySQL.  Now it uses SQLite3
```

### Configuration file ([example](https://github.com/vacoj/pirrigo/blob/master/init/appconfig.json">example</a>))

```javascript
{
    "pirri": {
        "welcome_message":"L/P is demo/demo",
        "utc_offset": -8,
        "monitor_interval": 60,
        "rain_skip": true,
        "use_rabbit": false,
        "date_format": "2006-01-02 15:04:05"
    },
    "rabbitmq": {
        "server": "192.168.111.50",
        "port": "5672",
        "user": "rabbit",
        "secret": "bunnyrabbit!!",
        "task_queue": "pirri_go_work_dev"
    },
    "sql": {
        "dbtype": "mysql",
        "server": "localhost",
        "user": "pirritesting",
        "secret": "pirritesting",
        "db": "pirritesting",
        "port": "3306"
    },
    "newrelic": {
        "active": false,
        "license_path": "../../../nr_key"
    },
    "redis": {
        "host": "localhost",
        "port": "6379"
    },
    "web": {
        "port": "8001",
        "user": "demo",
        "secret": "demo"
    },
    "weather": {
        "wunderground_key": "",
        "state_abbreviation": "CA",
        "city": "Atascadero",
        "units": "imperial",
        "station": "KCAATASC69"
    },
    "debug": {
        "pirri": true,
        "gorm": false,
        "settings": false,
        "simulate_gpio": true,
        "log_path": "pirrigo.log"
    }
}
```


### Running app

```bash
cd pirrigo/src/pirri
./pirri /path/to/config.json
```

## Notes

#### TODO

- Provide hardware assembly instructions
- Better automate initial stand-up and configuration of service.
- Finish making the front end less offensive.
- Make the calendar interactive (like in the original version, but prettier and more functional)

#### Manual submission of a station run with curl 

(when not using authentication)

``` bash
curl -X POST -d "{\"StationID\": 2, \"Duration\": 60}" http://localhost:8001/station/run
```


