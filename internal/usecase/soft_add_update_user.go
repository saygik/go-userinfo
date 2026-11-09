package usecase

import (
	"strconv"

	"github.com/saygik/go-userinfo/internal/entity"
)

func (u *UseCase) AddOneSoftwareUser(id string, softwareForm entity.SoftUser, editor string) (map[string]interface{}, error) {
	softID, err := strconv.Atoi(id)
	if err != nil {
		return nil, u.Error("неправильный id системы")
	}
	softwareForm.IdSoft = softID

	ticketID, err := normalizeSoftTicketID(softwareForm.GLPITicketID)
	if err != nil {
		return nil, err
	}
	softwareForm.GLPITicketID = ticketID

	permissions, err := normalizeSoftPermissionTickets(softwareForm.Permissions)
	if err != nil {
		return nil, err
	}
	softwareForm.Permissions = normalizeSoftUserPermissions(permissions, true)

	currentTime, err := CurrentTimeFormattedRFC3339()
	if err != nil {
		return nil, u.Error("ошибка получения текущей даты и времени в формате RFC3339")
	}

	user, err := u.repo.AddOneSoftwareUser(softwareForm, editor, currentTime)
	if err != nil {
		return nil, u.Error("ошибка SQL добавления пользователя в систему")
	}

	u.auditUserSoftwareChange(editor, UserSoftwareAuditCreate, user, userSoftwareAuditDetails(UserSoftwareAuditCreate, user))

	return u.softUserResponse(user), nil
}

func (u *UseCase) UpdateOneSoftwareUser(softwareForm entity.SoftUser, editor string) (map[string]interface{}, error) {
	if softwareForm.Permissions != nil {
		permissions, err := normalizeSoftPermissionTickets(softwareForm.Permissions)
		if err != nil {
			return nil, err
		}
		softwareForm.Permissions = normalizeSoftUserPermissions(permissions, false)
	}

	ticketID, err := normalizeSoftTicketID(softwareForm.GLPITicketID)
	if err != nil {
		return nil, err
	}
	softwareForm.GLPITicketID = ticketID

	formatted, err := CurrentTimeFormattedRFC3339()
	if err != nil {
		return nil, u.Error("ошибка получения текущей даты и времени в формате RFC3339")
	}

	oldUser, oldErr := u.repo.GetUserSoftwareByID(softwareForm.Id)

	user, err := u.repo.UpdateOneSoftwareUser(softwareForm, editor, formatted)
	if err != nil {
		return nil, u.Error("ошибка SQL изменения пользователя в системе")
	}

	details := ""
	if oldErr == nil {
		details = describeUserSoftwareChanges(oldUser, user)
	}
	u.auditUserSoftwareChange(editor, UserSoftwareAuditUpdate, user, details)

	return u.softUserResponse(user), nil
}
