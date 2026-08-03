import { DateRange } from "./date_range";
import { DateRangeFactory } from "./date_range.interface";

export class DefaultDateRangeFactory implements DateRangeFactory {
    create(startDate: Date, endDate: Date) {
        return new DateRange(startDate, endDate);
    }
}