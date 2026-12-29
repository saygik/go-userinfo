package usecase

import (
	"strings"

	"github.com/saygik/go-userinfo/internal/entity"
)

// GetGLPIUserGroupsByLogin возвращает группы GLPI пользователя по его логину.
func (u *UseCase) GetGLPIUserGroupsByLogin(login string) ([]entity.IdName, error) {
	login = strings.TrimSpace(login)
	if login == "" {
		return nil, u.Error("не указан логин пользователя")
	}

	glpiUser, err := u.glpi.GetUserByName(login)
	if err != nil {
		return nil, u.Error("пользователь не найден в системе GLPI")
	}

	groups, err := u.glpi.GetUserGroups(glpiUser.Id)
	if err != nil {
		return nil, u.Error("ошибка получения групп пользователя GLPI")
	}
	if groups == nil {
		groups = []entity.IdName{}
	}
	return groups, nil
}

// GetGLPIGroupLogins возвращает логины пользователей группы GLPI по её id.
func (u *UseCase) GetGLPIGroupLogins(groupID int) ([]string, error) {
	if groupID <= 0 {
		return nil, u.Error("неверный id группы GLPI")
	}

	users, err := u.glpi.GetGroupUsers(groupID)
	if err != nil {
		return nil, u.Error("ошибка получения пользователей группы GLPI")
	}

	logins := make([]string, 0, len(users))
	for _, one := range users {
		if one.Name != "" {
			logins = append(logins, one.Name)
		}
	}
	return logins, nil
}
