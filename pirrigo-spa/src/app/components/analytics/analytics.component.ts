import { Component, OnInit, AfterViewInit, ViewChild, ElementRef } from '@angular/core';
import { ApiClientService } from 'src/app/services/apiclient.service';
import { ChartTransformService } from 'src/app/services/chart-transform.service';

@Component({
  selector: 'app-analytics',
  templateUrl: './analytics.component.html',
  styleUrls: ['./analytics.component.css']
})
export class AnalyticsComponent implements OnInit, AfterViewInit {

  days = 14

  chartData: Record<number, any> = {}

  // 'natural' = ngx-charts' muted earth-tone scheme (scheme input takes a name, not an array)
  colorScheme = 'natural';

  // ngx-charts needs explicit pixel width; measure the chart area and keep it
  // in sync via ResizeObserver (fires on window resize AND when this tab
  // becomes visible — offsetWidth is 0 while the tab is hidden, which is why
  // the old `[view]="[containerRef.offsetWidth, 350]"` rendered broken charts).
  chartWidth = 600

  @ViewChild('chartsArea') chartsArea?: ElementRef<HTMLElement>

  constructor(
    private _api: ApiClientService,
    private _cts: ChartTransformService
  ) { }

  ngOnInit(): void {
    this.loadAllCharts()
  }

  ngAfterViewInit(): void {
    const ro = new ResizeObserver(() => this.measure())
    ro.observe(this.chartsArea!.nativeElement)
    this.measure()
  }

  measure(): void {
    const w = Math.floor(this.chartsArea?.nativeElement?.clientWidth ?? 0)
    if (w > 100) {
      this.chartWidth = w
    }
  }

  loadAllCharts(): void {
    // ponytail: load all 5 charts in parallel — each is independent
    for (let id = 1; id <= 5; id++) {
      // ids 1-3 are the 2d grouped bar charts (categories on the x-axis)
      const grouped = id <= 3;
      this._api.loadChartByID(id, this.days).subscribe(data => {
        this.chartData[id] = grouped
          ? this._cts.transformForGroupedBars(data)
          : this._cts.transformChartDataForNgxChartsWithStringLabels(data)
      })
    }
  }

  hasData(id: number): boolean {
    const d = this.chartData[id]
    return Array.isArray(d) && d.some((s: any) => s.series && s.series.length > 0)
  }

  // ponytail: short tick labels so dense x-axes don't overlap
  dateTick = (v: any) => String(v).slice(5)        // 2026-11-30 -> 11-30
  hourTick = (v: any) => String(v).split(':')[0]   // 00:00 -> 00
}