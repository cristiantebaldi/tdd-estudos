import { UserMapper } from './user_mapper';
import { UserEntity } from '../entities/user_entity';
import { User } from '../../../domain/entities/user';

describe('UserMapper', () => {
  it('toDomain converte UserEntity em UserDomain', () => {
    const userEntity = new UserEntity();
    userEntity.id = '1';
    userEntity.name = 'Alice';

    const userDomain = UserMapper.toDomain(userEntity);
    expect(userDomain.getId()).toBe('1');
    expect(userDomain.getName()).toBe('Alice');
  });

  it('toPersistence converte UserDomain em UserEntity', () => {
    const userDomain = new User('2','Bob');
    const userEntity = UserMapper.toPersistence(userDomain);
    expect(userEntity.id).toBe('2');
    expect(userEntity.name).toBe('Bob');
  });
});
