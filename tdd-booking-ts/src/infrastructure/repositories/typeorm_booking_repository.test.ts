import { DataSource, Repository } from "typeorm";
import { PropertyEntity } from "../persistence/entities/property_entity";
import { UserEntity } from "../persistence/entities/user_entity";
import { Booking } from "../../domain/entities/booking";
import { Property } from "../../domain/entities/property";
import { User } from "../../domain/entities/user";
import { DateRange } from "../../domain/value_objects/date_range";
import { BookingEntity } from "../persistence/entities/booking_entity";
import { TypeORMBookingRepository } from "./typeorm_booking_repository";

describe("TypeORMBookingRepository", () => {
    let dataSource: DataSource;
    let bookingRepository: TypeORMBookingRepository;

    beforeAll(async () => {
        dataSource = new DataSource({
            type: "better-sqlite3",
            database: ":memory:",
            dropSchema: true,
            entities: [BookingEntity, UserEntity, PropertyEntity],
            synchronize: true,
            logging: false,
        });
        await dataSource.initialize();

        bookingRepository = new TypeORMBookingRepository(
            dataSource.getRepository(BookingEntity)
        );
    });

    afterAll(async () => {
        await dataSource.destroy();
    });

    it("deve salvar uma propriedade com sucesso", async () => {
        const propertyRepository = dataSource.getRepository(PropertyEntity);
        const userRepository = dataSource.getRepository(UserEntity);

        const propertyEntity = propertyRepository.create({
            id: "1",
            name: "Casa na Praia",
            description: "Vista para o mar",
            maxGuests: 6,
            basePricePerNight: 200,
        });

        await propertyRepository.save(propertyEntity);

        const property = new Property(
            "1",
            "Casa na Praia",
            "Vista para o mar",
            6,
            200,
        );
        
        const userEntity = userRepository.create({
            id: "1",
            name: "John Doe",
        });

        await userRepository.save(userEntity);
        
        const user = new User(
            "1",
            "John Doe",
        );

        const dateRange = new DateRange(
            new Date("2024-12-20"),
            new Date("2024-12-25")
        )

        const booking = new Booking(
            "1",
            property,
            user,
            dateRange,
            4
        );

        await bookingRepository.save(booking);

        const savedBooking = await bookingRepository.findById("1");

        expect(savedBooking).not.toBeNull();
        expect(savedBooking?.getId()).toBe("1");
        expect(savedBooking?.getProperty().getId()).toBe("1");
        expect(savedBooking?.getUser().getId()).toBe("1");
    });

    it("deve retornar null ao buscar uma reserva inexistente", async () => {
        const booking = await bookingRepository.findById("999");
        expect(booking).toBeNull();
    });

    it("deve salvar uma propriedade com sucesso - fazendo um cancelamento posterior", async () => {
        const propertyRepository = dataSource.getRepository(PropertyEntity);
        const userRepository = dataSource.getRepository(UserEntity);

        const propertyEntity = propertyRepository.create({
            id: "1",
            name: "Casa na Praia",
            description: "Vista para o mar",
            maxGuests: 6,
            basePricePerNight: 200,
        });

        await propertyRepository.save(propertyEntity);

        const property = new Property(
            "1",
            "Casa na Praia",
            "Vista para o mar",
            6,
            200,
        );
        
        const userEntity = userRepository.create({
            id: "1",
            name: "John Doe",
        });

        await userRepository.save(userEntity);
        
        const user = new User(
            "1",
            "John Doe",
        );

        const dateRange = new DateRange(
            new Date("2024-12-20"),
            new Date("2024-12-25")
        )

        const booking = new Booking(
            "1",
            property,
            user,
            dateRange,
            4
        );

        await bookingRepository.save(booking);

        booking.cancel(new Date("2024-12-15"));
        await bookingRepository.save(booking);

        const updatedBooking = await bookingRepository.findById("1");

        expect(updatedBooking).not.toBeNull();
        expect(updatedBooking?.getStatus()).toBe("CANCELLED");
    });
});