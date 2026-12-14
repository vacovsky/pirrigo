import { Component, OnInit, AfterViewInit, ViewChild, ElementRef } from '@angular/core';
import { LegendPosition } from '@swimlane/ngx-charts';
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

  // right-position legends eat 2 of ngx-charts' 12 columns (chart renders at
  // 10/12 width); 'below' keeps the chart full-width like Daily Summary
  legendPos = LegendPosition.Below;

  // ngx-charts needs explicit pixel width. Measure each card's real content
  // box — .chart-row stacks below 900px, so a flat "area/2" guess is wrong
  // (and stale) in one mode or the other.
  fullChartW = 600
  halfChartW = 290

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
    const area = this.chartsArea?.nativeElement
    if (!area || area.clientWidth < 100) return
    // ponytail: card padding is 20px per side; clientWidth includes it
    const cw = (sel: string) => {
      const el = area.querySelector(sel) as HTMLElement | null
      return el ? el.clientWidth - 40 : 0
    }
    const full = cw('.chart-card:not(.half)')
    const half = cw('.chart-card.half')
    if (full > 100) this.fullChartW = full
    if (half > 100) this.halfChartW = half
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