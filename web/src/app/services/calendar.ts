import { CalendarApi } from '../../features/calendar/adapter/api/calendarApi';
import { CalendarUseCases } from '../../features/calendar/usecase/calendarUseCases';
import { defineService } from '../serviceKit';

declare module '../serviceKit' {
  interface Services {
    calendar: CalendarUseCases;
  }
}

export const service = defineService('calendar', (http) => new CalendarUseCases(new CalendarApi(http)));
