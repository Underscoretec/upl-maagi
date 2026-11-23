import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'

export interface CalendarEvent {
  id: string
  title: string
  description?: string
  start_time: string
  end_time?: string
  is_all_day: boolean
  location?: string
  event_type?: string
  calendar_event_type?: string
  attendees?: string[]
  status: string
  schedule_id?: string
  metadata?: Record<string, any>
}

export interface CreateCalendarEventRequest {
  definition_id: string
  event_title: string
  event_description?: string
  event_location?: string
  event_start_time: string
  event_end_time?: string
  is_all_day?: boolean
  calendar_event_type?: string
  event_attendees?: string[]
  event_reminder_minutes?: number
  config?: Record<string, any>
}

class SchedulesApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 15000 })
  }

  async getCalendarEvents(startDate: string, endDate: string): Promise<CalendarEvent[]> {
    const response = await this.client.get(`/schedules/calendar`, {
      params: { start_date: startDate, end_date: endDate }
    })
    const data = handleApiResponse(response)
    return data.events || data || []
  }

  async createCalendarEvent(req: CreateCalendarEventRequest): Promise<any> {
    const response = await this.client.post('/schedules/events', req)
    return handleApiResponse(response)
  }

  async getScheduleDefinitions(): Promise<any[]> {
    try {
      const response = await this.client.get('/schedules/definitions', {
        params: { category: 'calendar_event', limit: 50 }
      })
      const data = handleApiResponse(response)
      return data.definitions || data.items || data || []
    } catch {
      return []
    }
  }
}

export const schedulesApi = new SchedulesApiService()
