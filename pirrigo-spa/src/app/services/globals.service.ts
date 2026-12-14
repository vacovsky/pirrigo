import { Injectable } from '@angular/core';
import { HttpHeaders } from '@angular/common/http';

@Injectable({
  providedIn: 'root'
})
export class GlobalsService {

  public currentPage: string = "stations";
  // public uriStem: string = "";  // set to the API origin if the SPA is served from elsewhere
  public uriStem: string = "" 

  public headers: HttpHeaders = new HttpHeaders({
    'Accept': 'application/json',
    'Content-Type': 'application/json'
  });

  public statusRefreshRateMs: number = 3000;

  constructor() { }
}
