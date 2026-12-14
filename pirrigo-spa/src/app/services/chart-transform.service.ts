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

  // ngx-charts bar-*-2d puts each results item on the x-axis and draws its
  // .series as the bars inside that band — so categories (zones/days) must be
  // the outer level and the run-type series the inner bars. The line-chart
  // transform above is the opposite orientation.
  transformForGroupedBars(input: ChartData): NgxChartData[] {
    const result: NgxChartData[] = [];
    if (input == undefined) return result;
    for (let i = 0; i < input.Labels.length; i++) {
      const group = new NgxChartData();
      group.name = String(input.Labels[i]);
      group.label = group.name;
      group.series = input.Series.map((s, si) => {
        const pt = new NgxChartSeries();
        pt.name = s;
        pt.label = s;
        pt.value = Number(input.Data[si][i]);
        return pt;
      });
      result.push(group);
    }
    return result;
  }
}