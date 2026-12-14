import { Component, OnInit } from '@angular/core';
import { ApiClientService } from 'src/app/services/apiclient.service';
import { Gpio } from 'src/app/structs/gpio';

@Component({
  selector: 'app-settings',
  templateUrl: './settings.component.html',
  styleUrls: ['./settings.component.css']
})
export class SettingsComponent implements OnInit {


  gpioList: Gpio[]
  gpioCurrentCommon: Gpio

  // seasonal shut-off: '' = no snooze; otherwise a YYYY-MM-DD resume date
  snoozeUntil: string = '';
  snoozed: boolean = false;

  constructor(
    private _api: ApiClientService
  ) { }


  ngOnInit(): void {
    this._api.getAllGPIOs().subscribe((data) => {
      this.gpioList = data.gpios
      for (let g of data.gpios) {
        if (g.Common == true) {
          this.gpioCurrentCommon = g
        }
      }
    })
    this._api.getSnooze().subscribe((s: any) => {
      this.snoozeUntil = s.snoozeUntil || ''
      this.snoozed = s.snoozed
    })
  }


  setCommon(gpio: number): void {
    this._api.setCommonWireGpio(gpio).subscribe(() => {
      this.ngOnInit()
    })
  }

  setSnooze(): void {
    if (!this.snoozeUntil) { return }
    this._api.postSnooze(this.snoozeUntil).subscribe((s: any) => {
      this.snoozeUntil = s.snoozeUntil
      this.snoozed = s.snoozed
    })
  }

  clearSnooze(): void {
    this._api.postSnooze('').subscribe((s: any) => {
      this.snoozeUntil = ''
      this.snoozed = s.snoozed
    })
  }
}
