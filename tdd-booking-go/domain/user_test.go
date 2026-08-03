package domain

import (
	"testing"
)

func TestNewUser(t *testing.T) {
	t.Run("deve criar um instância de User com ID e Nome", func(t *testing.T) {
		user, err := NewUser("1", "João Silva")
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if user.ID() != "1" {
			t.Errorf("esperava ID '1', obteve %s", user.ID())
		}
		if user.Name() != "João Silva" {
			t.Errorf("esperava Name 'João Silva', obteve %s", user.Name())
		}
	})

	t.Run("deve lançar um erro se o nome for vazio", func(t *testing.T) {
		_, err := NewUser("1", "")
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "O nome é obrigatório" {
			t.Errorf("mensagem de erro incorreta: esperava 'O nome é obrigatório', obteve '%s'", err.Error())
		}
	})

	t.Run("deve lançar um erro se o ID for vazio", func(t *testing.T) {
		_, err := NewUser("", "João")
		if err == nil {
			t.Fatal("esperava um erro, obteve nil")
		}
		if err.Error() != "O ID é obrigatório" {
			t.Errorf("mensagem de erro incorreta: esperava 'O ID é obrigatório', obteve '%s'", err.Error())
		}
	})
}
