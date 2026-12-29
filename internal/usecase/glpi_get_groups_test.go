package usecase

import (
	"errors"
	"testing"

	"github.com/saygik/go-userinfo/internal/entity"
)

type groupsTestGLPI struct {
	GLPI
	users []entity.IdName
	err   error
}

func (s groupsTestGLPI) GetGroupUsers(int) ([]entity.IdName, error) {
	return s.users, s.err
}

type groupsTestAD struct {
	AD
	domains map[string]bool
}

func (s groupsTestAD) IsDomainExist(domain string) bool {
	return s.domains[domain]
}

type groupsTestRedis struct {
	Redis
	fields map[string]string
}

func (s groupsTestRedis) GetKeyFieldValue(key, field string) (string, error) {
	val, ok := s.fields[field]
	if !ok {
		return "", errors.New("not found")
	}
	return val, nil
}

func TestGetGLPIGroupUsers(t *testing.T) {
	uc := &UseCase{
		glpi: groupsTestGLPI{users: []entity.IdName{
			{Id: 1, Name: "ivanov@example.local"},
			{Id: 2, Name: "petrov@example.local"},
			{Id: 3, Name: ""},
		}},
		ad: groupsTestAD{domains: map[string]bool{"example.local": true}},
		redis: groupsTestRedis{fields: map[string]string{
			"ivanov@example.local": `{"displayName":"Иванов Иван"}`,
		}},
	}

	got, err := uc.GetGLPIGroupUsers(5)
	if err != nil {
		t.Fatalf("GetGLPIGroupUsers() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d users, want 2", len(got))
	}
	if got[0].Login != "ivanov@example.local" || got[0].DisplayName != "Иванов Иван" {
		t.Fatalf("unexpected first user: %#v", got[0])
	}
	if got[1].Login != "petrov@example.local" || got[1].DisplayName != "" {
		t.Fatalf("unexpected second user: %#v", got[1])
	}
}

func TestGetGLPIGroupUsersInvalidID(t *testing.T) {
	uc := &UseCase{}
	if _, err := uc.GetGLPIGroupUsers(0); err == nil {
		t.Fatal("expected error for zero group id")
	}
}
