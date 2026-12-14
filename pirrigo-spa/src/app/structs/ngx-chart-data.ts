
export class NgxChartData {
    name: string
    // ngx-charts bar-*-2d getGroupDomain/getInnerDomain read raw .label (no name fallback)
    label: string
    series: NgxChartSeries[]
}

export class NgxChartSeries {
    name: string
    label: string
    value: any
}
