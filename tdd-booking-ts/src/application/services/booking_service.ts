import { randomUUID } from "node:crypto";
import { Booking } from "../../domain/entities/booking";
import { BookingRepository } from "../../domain/repositories/booking_repository";
import { CreateBookingDTO } from "../dtos/create_booking_dto";
import { PropertyService } from "./property_service";
import { UserService } from "./user_service";
import { DateRangeFactory } from "../../domain/value_objects/date_range.interface";

export class BookingService {
    constructor(
        private readonly bookingRepository: BookingRepository,
        private readonly propertyService: PropertyService,
        private readonly userService: UserService,
        private readonly dateRangeFactory: DateRangeFactory,
    ) {}

    async createBooking(dto: CreateBookingDTO): Promise<Booking> {
        const property = await this.propertyService.findPropertyById(
            dto.propertyId
        );

        if (!property) {
            throw new Error("Propriedade não encontrada.");
        }

        const guest = await this.userService.findUserById(
            dto.guestId
        );

        if (!guest) {
            throw new Error("Usuário não encontrado.")
        }

        const dateRange = this.dateRangeFactory.create(dto.startDate, dto.endDate);

        const booking = new Booking(
            randomUUID(),
            property,
            guest,
            dateRange,
            dto.guestCount,
        );

        await this.bookingRepository.save(booking);
        return booking;
    }

    async cancelBooking(bookingId: string): Promise<void> {
        const booking = await this.bookingRepository.findById(bookingId);

        if (!booking) {
            throw new Error("Reserva não encontrada.");
        }

        booking?.cancel(new Date());
        await this.bookingRepository.save(booking!);
        
    }


}