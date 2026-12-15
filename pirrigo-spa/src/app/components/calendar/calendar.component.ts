import { Component, OnInit, Inject, AfterViewInit } from '@angular/core';
import { CalendarEvent } from 'calendar-utils';
import { ApiClientService } from 'src/app/services/apiclient.service';
import { StationSchedule } from 'src/app/structs/station-schedule';
import { Station } from 'src/app/structs/station';
import * as moment from 'moment';
import { MatDialog, MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';

@Component({
  selector: 'app-calendar',
  templateUrl: './calendar.component.html',
  styleUrls: ['./calendar.component.css']
})
export class CalendarComponent implements OnInit {

  schedules: StationSchedule[] = [];
  viewDate: Date;
  events: CalendarEvent[];
  colors: any = {
    green: {
      primary: '#2e7d32',
      secondary: '#e8f5e9',
    },
  };

  constructor(
    private _api: ApiClientService,
    public dialog: MatDialog
  ) { }

  ngOnInit(): void {
    this.viewDate = new Date();
    this.loadSchedule()
  }

  loadSchedule() {
    this._api.getStationSchedules().subscribe(
      (data) => {
        this.schedules = data.stationSchedules
        this.events = this.convertScheduleToCalendarEvents()
      }
    )
  }

  prevWeek(): void {
    this.viewDate = moment(this.viewDate).subtract(1, 'week').toDate()
    this.events = this.convertScheduleToCalendarEvents()
  }

  nextWeek(): void {
    this.viewDate = moment(this.viewDate).add(1, 'week').toDate()
    this.events = this.convertScheduleToCalendarEvents()
  }

  today(): void {
    this.viewDate = new Date()
    this.events = this.convertScheduleToCalendarEvents()
  }

  openNewScheduleDialog(): void {
    let sch = new StationSchedule()
    sch.StartDate = moment(new Date().setHours(0, 0, 0, 0)).toDate();
    sch.EndDate = moment().add(15, "y").toDate();
    sch.Duration = 900 // 15 min default — undefined/60 renders NaN in the dialog slider
    this.openDialog(sch)
  }

  eventClicked({ event }: { event: CalendarEvent }): void {
    // schedule travels on the event's meta — no more JSON stuffed into the title
    this.openDialog(event.meta?.schedule)
  }

  convertScheduleToCalendarEvents(): CalendarEvent[] {
    let events: CalendarEvent[] = [];
    let d: moment.Moment = moment(this.viewDate).startOf('week');
    for (let i = 0; i < 7; i++, d = d.clone().add(1, 'd')) {
      let dow = d.format('dddd');
      for (let event of this.schedules) {
        if ((event as any)[dow]) {
          let hm = this.convertMilIntTo12h(event.StartTime)
          let start: moment.Moment = d.clone().add(hm[0], 'h').add(hm[1], "m")
          let end: Date = start.clone().add(event.Duration, "s").toDate()
          events.push({
            id: event.ID,
            start: start.toDate(),
            end: end,
            title: `Zone ${event.StationID} · ${event.Duration / 60} min`,
            color: this.colors.green,
            allDay: false,
            resizable: { beforeStart: false, afterEnd: false },
            draggable: false,
            meta: { schedule: event },
          })
        }
      }
    }
    return events
  }

  convertMilIntTo12h(mt: number | string): string[] {
    mt = mt.toString()
    return [mt.substring(0, mt.length - 2), mt.substring(mt.length - 2, mt.length)];
  }

  openDialog(es: StationSchedule): void {
    const dialogRef = this.dialog.open(EditScheduleDialog, {
      data: es
    });

    dialogRef.afterClosed().subscribe(result => {
      this.loadSchedule()
    });
  }

  submitScheduleChange(schedule: StationSchedule): void {
    this._api.postStationScheduleChange(schedule).subscribe((data) => {
      this.schedules = data.stationSchedules
      this.events = this.convertScheduleToCalendarEvents()
    })
  }
}


@Component({
  styleUrls: ['./calendar.component.css'],
  selector: 'dialog-scheduleform',
  templateUrl: `./dialog-scheduleform.html`,
})
export class EditScheduleDialog implements OnInit, AfterViewInit {

  tempStartTime: string;
  tempStation: Station;
  tempStationsList: Station[];

  constructor(
    private _api: ApiClientService,
    public dialogRef: MatDialogRef<EditScheduleDialog>,
    @Inject(MAT_DIALOG_DATA) public data: StationSchedule,
  ) { }


  ngOnInit() {
    // prefill the time picker so editing shows the schedule's current start time
    if (this.data.StartTime != undefined) {
      let s = this.data.StartTime.toString().padStart(4, '0')
      this.tempStartTime = `${s.slice(0, 2)}:${s.slice(2)}`
    }
    if (this.data.StationID == undefined) {
      this._api.getAllStations().subscribe(stationdata => {
        this.tempStationsList = stationdata.stations
      })

    } else {
      this._api.getStationForScheduleEdit(this.data.StationID).subscribe(stationdata => {
        this.tempStation = stationdata
      })
    }
  }

  ngAfterViewInit() {
  }

  setStationId(event: any): void {
    this.data.StationID = event.value
  }

  setStartTime(event: string): void {
    this.tempStartTime = event
    this.data.StartTime = Number(event.replace(":", ""))
  }

  setDuration(event: any): void {
    // valueChange emits the number directly (native change events carry no .value)
    this.data.Duration = event * 60
  }

  formatSliderLabel(value: number) {
    return `${value}m`;
  }

  deleteScheduleItem(id: number): void {
    this._api.deleteStationScheduleItem(id).subscribe((d) => {
      this.dialogRef.close();
    })
  }

  submitScheduleChange(schedule: StationSchedule): void {
    this._api.postStationScheduleChange(schedule).subscribe(() => {
      this.dialogRef.close();
    })
  }

  closeEditSchedule() {
    this.dialogRef.close();
  }

}