import express from "express";
import request from "supertest";
import { DataSource } from "typeorm";
import { TypeORMUserRepository } from "../repositories/typeorm_user_repository";
import { TypeORMPropertyRepository } from "../repositories/typeorm_property_repository";
import { UserService } from "../../application/services/user_service";
import { PropertyService } from "../../application/services/property_service";
import { UserController } from "./user_controller";
import { UserEntity } from "../persistence/entities/user_entity";
import { PropertyEntity } from "../persistence/entities/property_entity";
import { BookingEntity } from "../persistence/entities/booking_entity";

const app = express();
app.use(express.json());

let dataSource: DataSource;
let userRepository: TypeORMUserRepository;
let propertyRepository: TypeORMPropertyRepository;
let userService: UserService;
let propertyService: PropertyService;
let userController: UserController;

beforeAll(async () => {
    dataSource = new DataSource({
        type: "better-sqlite3",
        database: ":memory:",
        dropSchema: true,
        entities: [UserEntity, PropertyEntity, BookingEntity],
        synchronize: true,
        logging: false,
    });

    await dataSource.initialize();

    userRepository = new TypeORMUserRepository(
        dataSource.getRepository(UserEntity),
    );
    propertyRepository = new TypeORMPropertyRepository(
        dataSource.getRepository(PropertyEntity),
    );

    userService = new UserService(userRepository);
    propertyService = new PropertyService(propertyRepository);
    userController = new UserController(userService);

    app.post("/users", (req, res, next) => {
        userController.createUser(req, res).catch((err) => next(err));
    });
});

afterAll(async () => {
    await dataSource.destroy();
});

describe("UserController", () => {
    it("deve criar um usuário com sucesso", async () => {
        const response = await request(app).post("/users").send({
            name: "Teste Guest",
        });

        expect(response.status).toBe(201);
        expect(response.body.message).toBe("Usuário criado com sucesso.");
        expect(response.body.user).toHaveProperty("id");
        expect(response.body.user.name).toBe("Teste Guest");
    });

    it("deve retornar erro com código 400 e mensagem 'O campo nome é obrigatório.' ao enviar um nome vazio", async () => {
        const response = await request(app).post("/users").send({
            name: "",
        });

        expect(response.status).toBe(400);
        expect(response.body.message).toBe("O campo nome é obrigatório.");
    });
});
