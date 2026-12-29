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

// GetGLPIGroupUsers возвращает логины пользователей группы GLPI по её id
// и displayName из AD, если пользователь там найден.
func (u *UseCase) GetGLPIGroupUsers(groupID int) ([]entity.GLPIGroupUser, error) {
	if groupID <= 0 {
		return nil, u.Error("неверный id группы GLPI")
	}

	users, err := u.glpi.GetGroupUsers(groupID)
	if err != nil {
		return nil, u.Error("ошибка получения пользователей группы GLPI")
	}

	result := make([]entity.GLPIGroupUser, 0, len(users))
	for _, one := range users {
		if one.Name == "" {
			continue
		}
		result = append(result, entity.GLPIGroupUser{
			Login:       one.Name,
			DisplayName: u.glpiUserDisplayName(one.Name),
		})
	}
	return result, nil
}

// glpiUserDisplayName возвращает displayName пользователя из AD по логину GLPI.
func (u *UseCase) glpiUserDisplayName(login string) string {
	user, err := u.GetUserShort(login)
	if err != nil {
		return ""
	}
	if val, ok := user["displayName"]; ok {
		if displayName, ok := val.(string); ok {
			return displayName
		}
	}
	return ""
}
