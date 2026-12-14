import { Injectable } from '@angular/core';
import { ChartData } from '../structs/chart-data';
import { NgxChartData, NgxChartSeries } from '../structs/ngx-chart-data';

@Injectable({
  providedIn: 'root'
})
export class ChartTransformService {

  constructor() { }

  // ponytail: the unix-label variant + moment import were dead code — removed
  transformChartDataForNgxChartsWithStringLabels(input: ChartData): NgxChartData[] {
    let result: NgxChartData[] = [];
    if (input != undefined) {
      let counter = 0
      for (var series of input.Series) {
        let dataCounter = 0;
        let data: NgxChartData = new NgxChartData();

        data.series = [];
        data.name = series;
        data.label = series;

        while (dataCounter < input.Data[counter].length) {
          let seriesData = new NgxChartSeries();
          // ponytail: String() keeps numeric labels (station IDs) ordinal — ngx-charts would
          // otherwise pick a linear x-scale and bar bands break
          seriesData.name = String(input.Labels[dataCounter])
          seriesData.label = seriesData.name
          seriesData.value = Number(input.Data[counter][dataCounter])
          data.series.push(seriesData)
          dataCounter++;
        }
        result.push(
          data
        )
        counter++;
      }
    }

    return result
  }
}