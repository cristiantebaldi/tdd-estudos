import { PropertyMapper } from './property_mapper';
import { PropertyEntity } from '../entities/property_entity';
import { Property } from '../../../domain/entities/property';

describe('PropertyMapper', () => {
  it('deve converter PropertyEntity em Property corretamente', () => {
    const propertyEntity = new PropertyEntity();
    propertyEntity.id = '1';
    propertyEntity.name = 'Chalé';
    propertyEntity.description = 'Local aconchegante.';
    propertyEntity.maxGuests = 4;
    propertyEntity.basePricePerNight = 150;

    const propertyDomain = PropertyMapper.toDomain(propertyEntity);

    expect(propertyDomain.getId()).toBe('1');
    expect(propertyDomain.getName()).toBe('Chalé');
    expect(propertyDomain.getBasePricePerNight()).toBe(150);
  });

  it('deve lançar erro de validação ao faltar campos obrigatórios no PropertyEntity', () => {
    const propertyEntity = new PropertyEntity();
    propertyEntity.id = '1';
    propertyEntity.description = 'Local aconchegante.';
    propertyEntity.maxGuests = 4;
    propertyEntity.basePricePerNight = 150;

    expect(() => PropertyMapper.toDomain(propertyEntity)).toThrow(
      'O nome é obrigatório'
    );
  });

  it('deve converter Property para PropertyEntity corretamente', () => {
    const propertyDomain = new Property('2','Chalé de madeira','Quente e com clima frio.',2,100);
    const propertyEntity = PropertyMapper.toPersistence(propertyDomain);

    expect(propertyEntity.id).toBe('2');
    expect(propertyEntity.name).toBe('Chalé de madeira');
    expect(propertyEntity.basePricePerNight).toBe(100);
  });
});
