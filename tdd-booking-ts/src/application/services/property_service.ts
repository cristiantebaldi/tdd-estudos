import { randomUUID } from "node:crypto";
import { Property } from "../../domain/entities/property";
import { PropertyRepository } from "../../domain/repositories/property_repository";

export class PropertyService {
    constructor(private readonly propertyRepository: PropertyRepository) {}

    async findPropertyById(id: string): Promise<Property | null> {
        return this.propertyRepository.findById(id);
    }

    async createProperty(
        name: string,
        description: string,
        maxGuests: number,
        basePricePerNight: number,
    ): Promise<Property> {
        if (!name) {
            throw new Error("O nome da propriedade é obrigatório.");
        }

        if (maxGuests <= 0) {
            throw new Error("A capacidade máxima deve ser maior que zero.");
        }

        if (basePricePerNight == null) {
            throw new Error("O preço base por noite é obrigatório.");
        }

        const property = new Property(
            randomUUID(),
            name,
            description,
            maxGuests,
            basePricePerNight,
        );

        await this.propertyRepository.save(property);
        return property;
    }
}