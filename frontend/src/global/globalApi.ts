export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL

export const API_ENDPOINTS = {
  OPD: {
    get ALERTS_SSE() { return `${process.env.NEXT_PUBLIC_API_URL}/api/opd/alerts` },
    HISTORY(days: number) { return `${process.env.NEXT_PUBLIC_API_URL}/api/opd/history?days=${days}` },
  },
}
