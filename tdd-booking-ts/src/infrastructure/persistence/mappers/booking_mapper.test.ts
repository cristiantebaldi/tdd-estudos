import { BookingMapper } from './booking_mapper';
import { BookingEntity } from '../entities/booking_entity';
import { PropertyEntity } from '../entities/property_entity';
import { UserEntity } from '../entities/user_entity';
import { Booking } from '../../../domain/entities/booking';
import { Property } from '../../../domain/entities/property';
import { User } from '../../../domain/entities/user';
import { DateRange } from '../../../domain/value_objects/date_range';

describe('BookingMapper', () => {
  it('deve converter BookingEntity em Booking corretamente', () => {
    const propertyEntity = new PropertyEntity();
    propertyEntity.id = '1';
    propertyEntity.name = 'Casa na praia';
    propertyEntity.description = 'Uma bela vista.';
    propertyEntity.maxGuests = 2;
    propertyEntity.basePricePerNight = 100;

    const userEntity = new UserEntity();
    userEntity.id = '1';
    userEntity.name = 'John Doe';

    const bookingEntity = new BookingEntity();
    bookingEntity.id = '1';
    bookingEntity.property = propertyEntity;
    bookingEntity.guest = userEntity;
    bookingEntity.startDate = new Date('2026-01-05');
    bookingEntity.endDate = new Date('2026-01-11');
    bookingEntity.guestCount = 2;
    bookingEntity.totalPrice = 200;
    bookingEntity.status = 'CONFIRMED';

    const domain = BookingMapper.toDomain(bookingEntity);

    expect(domain.getId()).toBe('1');
    expect(domain.getProperty().getId()).toBe('1');
    expect(domain.getUser().getId()).toBe('1');
    expect(domain.getDateRange().getStartDate().toISOString()).toBe(bookingEntity.startDate.toISOString());
    expect(domain.getTotalPrice()).toBe(200);
  });

  it('deve lançar erro de validação ao faltar campos obrigatórios no BookingEntity', () => {
    const propertyEntity = new PropertyEntity();
    propertyEntity.id = '1';
    propertyEntity.description = 'Uma bela vista.';
    propertyEntity.maxGuests = 2;
    propertyEntity.basePricePerNight = 100;

    const userEntity = new UserEntity();
    userEntity.id = '1';
    userEntity.name = 'John Doe';

    const bookingEntity = new BookingEntity();
    bookingEntity.id = '1';
    bookingEntity.property = propertyEntity;
    bookingEntity.guest = userEntity;
    bookingEntity.startDate = new Date('2026-01-05');
    bookingEntity.endDate = new Date('2026-01-11');
    bookingEntity.guestCount = 2;
    bookingEntity.totalPrice = 200;
    bookingEntity.status = 'CONFIRMED';

    expect(() => BookingMapper.toDomain(bookingEntity)).toThrow(
      'O nome é obrigatório'
    );
  });

  it('deve converter Booking para BookingEntity corretamente', () => {
    const propertyDomain = new Property('2','Casa de campo','Diversos lagos.',2,120);
    const userDomain = new User('2','Guest2');
    const dateRange = new DateRange(new Date('2026-02-08'), new Date('2026-02-15'));
    const booking = new Booking('2', propertyDomain, userDomain, dateRange, 2);
    booking['totalPrice'] = 480;
    booking['status'] = 'CONFIRMED';

    const bookingEntity = BookingMapper.toPersistence(booking);
    expect(bookingEntity.id).toBe('2');
    expect(bookingEntity.property.id).toBe('2');
    expect(bookingEntity.guest.id).toBe('2');
    expect(bookingEntity.totalPrice).toBe(480);
    expect(bookingEntity.status).toBe('CONFIRMED');
  });
});
