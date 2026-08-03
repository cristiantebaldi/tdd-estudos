# Projeto de Estudo TDD - TypeScript e Go

Este repositório é um projeto de estudo sobre Test-Driven Development (TDD). Ele contém duas implementações paralelas do mesmo domínio de reserva/booking:

- `tdd-booking-ts/` — implementação em **TypeScript**.
- `tdd-booking-go/` — implementação em **Go**.

O objetivo é comparar a estrutura, os testes e as regras de negócio entre as duas linguagens, mantendo a mesma abordagem de arquitetura e de cobertura de testes.

## Estrutura do repositório

- `tdd-booking-ts/`
  - `src/` — código fonte TypeScript.
  - `application/`, `domain/`, `infrastructure/` — organização por camadas.
  - testes unitários e E2E com `jest` e `supertest`.

- `tdd-booking-go/`
  - código fonte Go organizado em `application/`, `domain/`, `infrastructure/`.
  - testes com `go test`.

## Como rodar os testes

### TypeScript

1. Abra um terminal em `tdd-booking-ts/`.
2. Instale dependências (se ainda não instalou):

```bash
cd tdd-booking-ts
npm install
```

3. Rode a suíte de testes:

```bash
npm test
```

Isso executa os testes `jest` para a aplicação TypeScript.

### Go

1. Abra um terminal em `tdd-booking-go/`.
2. Rode a suíte de testes Go:

```bash
cd tdd-booking-go
go test ./...
```

Isso executa todos os testes de unidade e integração presentes no projeto Go.

## Observações

- Ambos os projetos foram desenvolvidos com foco em TDD, portanto a maior parte da lógica está coberta por testes.
- O projeto Go foi construído para refletir a mesma arquitetura e casos de teste da versão TypeScript.
- Não há servidor de aplicação principal obrigatório; o foco é a lógica e os testes.

## Contato

Este repositório serve como base de estudo e referência para práticas de TDD em duas linguagens diferentes.