import { DateRange } from "./date_range";

export interface DateRangeFactory {
    create(startDate: Date, endDate: Date): DateRange;
}