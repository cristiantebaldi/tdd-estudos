package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cristiantebaldi/tdd-booking-go/application"
	"github.com/cristiantebaldi/tdd-booking-go/infrastructure/repository"
)

func TestUserControllerE2E(t *testing.T) {
	fakeUserRepo := repository.NewFakeUserRepository()
	userService := application.NewUserService(fakeUserRepo)
	controller := NewUserController(userService)

	mux := http.NewServeMux()
	mux.HandleFunc("/users", controller.CreateUser)

	t.Run("deve criar um usuário com sucesso", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"name": "Teste Guest"})
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusCreated {
			t.Fatalf("esperava status 201, obteve %d", res.Code)
		}

		var response CreateUserResponse
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response.Message != "Usuário criado com sucesso." {
			t.Errorf("esperava mensagem correta, obteve %s", response.Message)
		}
		if response.User.Name != "Teste Guest" {
			t.Errorf("esperava nome 'Teste Guest', obteve %s", response.User.Name)
		}
	})

	t.Run("deve retornar erro com código 400 e mensagem 'O campo nome é obrigatório.' ao enviar um nome vazio", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"name": ""})
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()

		mux.ServeHTTP(res, req)

		if res.Code != http.StatusBadRequest {
			t.Fatalf("esperava status 400, obteve %d", res.Code)
		}

		var response map[string]string
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("erro ao decodificar response: %v", err)
		}

		if response["message"] != "O campo nome é obrigatório." {
			t.Errorf("esperava mensagem obrigatória, obteve %s", response["message"])
		}
	})
}
