import { randomUUID } from "node:crypto";
import { User } from "../../domain/entities/user";
import { UserRepository } from "../../domain/repositories/user_repository";

export class UserService {
    constructor(private readonly userRepository: UserRepository) {}

    async findUserById(id: string): Promise<User | null> {
        return this.userRepository.findById(id);
    }

    async createUser(name: string): Promise<User> {
        if (!name) {
            throw new Error("O campo nome é obrigatório.");
        }

        const user = new User(randomUUID(), name);
        await this.userRepository.save(user);
        return user;
    }
}