package entity

import "strings"

type SoftwareGroup struct {
	Id            int64  `db:"id" json:"id"`
	Name          string `db:"name" json:"name"`
	GroupMatt     string `db:"group_matt_channel" json:"group_matt_channel"`
	GroupCalendar int    `db:"group_calendar" json:"group_calendar"`
}

type Software struct {
	Id           int64                    `db:"id" json:"id"`
	Name         string                   `db:"name" json:"name"`
	Ename        string                   `db:"ename" json:"company"`
	Login        string                   `db:"login" json:"login,omitempty"`
	Comment      string                   `db:"comment" json:"comment"`
	Locations    string                   `db:"locations" json:"locations,omitempty"`
	Manufacture  string                   `db:"manufacture" json:"manufacture"`
	Description1 string                   `db:"description1" json:"description1"`
	Description2 string                   `db:"description2" json:"description2"`
	Murl         string                   `db:"murl" json:"manual_url"`
	Durl         string                   `db:"durl" json:"icon_url"`
	IsRecursive  int64                    `db:"is_recursive" json:"is_recursive"`
	Categorie    int64                    `db:"categorie" json:"categorie"`
	Admins       []map[string]interface{} `json:"tech_users"`
	Groups       []SoftwareGroup          `json:"groups"`
	MailTemplate SoftwareMailTemplate     `json:"mail_template"`
}

// SoftwareMailTemplate — шаблон письма об истечении полномочий в системе.
// Если пользовательский шаблон не задан, используются DefaultSubject/DefaultBody.
type SoftwareMailTemplate struct {
	Subject        string `json:"subject"`
	Body           string `json:"body"`
	IsCustom       bool   `json:"is_custom"`
	UpdatedAt      string `json:"updated_at,omitempty"`
	UpdatedBy      string `json:"updated_by,omitempty"`
	DefaultSubject string `json:"default_subject"`
	DefaultBody    string `json:"default_body"`
}

type SoftwareJournal struct {
	Id             string `db:"id" json:"id"`
	Url            string `db:"url" json:"url"`
	DocType        string `db:"doc_type" json:"doc_type"`
	ItemId         int64  `db:"item_id" json:"item_id"`
	Name           string `db:"name" json:"name"`
	Content        string `db:"content" json:"content"`
	Date           string `db:"date_creation" json:"date_creation"`
	DateResolved   string `db:"date_resolved" json:"date_resolved"`
	ExecutionTime  string `db:"execution_time" json:"execution_time"`
	RequestType    string `db:"request_type" json:"request_type"`
	FailCategory   string `db:"fail_category" json:"fail_category"`
	FailCategoryId string `db:"fail_category_id" json:"fail_category_id"`
}

//Clients      int64                    `db:"clients" json:"clients"`
//	Users_id_tech int64  `db:"users_id_tech" json:"users_id_tech"`
//	Extauth       int64  `db:"extauth" json:"ext_auth"`
// GroupMatt        string                   `db:"group_matt_channel" json:"group_matt_channel"`
// GroupCalendar    int                      `db:"group_calendar" json:"group_calendar"`
// Groups_id_tech_s string                   `db:"groups_id_tech_s" json:"groups_id_tech_s"` // "1,2,5"
// GroupNames_s     string                   `db:"group_names_s" json:"group_names_s"`       // "Group1, Group2"
// Groups_id_tech   []int64                  `db:"-" json:"groups_id_tech"`
// GroupNames       []string                 `db:"-" json:"group_names"`

func (s *Software) GroupNames() string {
	if len(s.Groups) == 0 {
		return ""
	}

	names := make([]string, 0, len(s.Groups))
	for _, group := range s.Groups {
		names = append(names, group.Name)
	}
	return strings.Join(names, ", ")
}
func (s *Software) HasTechGroup(groupID int64) bool {
	for _, group := range s.Groups {
		if group.Id == groupID {
			return true
		}
	}
	return false
}

type SoftwareAdmins struct {
	Id   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type SoftwareForm struct {
	Id   int64  `form:"id" json:"id" binding:"required,number"`
	User string `form:"user" json:"user"`
}

const (
	SoftUserMainPermissionName    = "Основные полномочия"
	SoftUserAccountStatusActive   = "active"
	SoftUserAccountStatusDisabled = "disabled"
	SoftUserAccountStatusBlocked  = "blocked"
	SoftUserAccountStatusDeleted  = "deleted"
)

// NormalizeSoftUserAccountStatus приводит неизвестный/пустой статус к active.
func NormalizeSoftUserAccountStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case SoftUserAccountStatusDisabled:
		return SoftUserAccountStatusDisabled
	case SoftUserAccountStatusBlocked:
		return SoftUserAccountStatusBlocked
	case SoftUserAccountStatusDeleted:
		return SoftUserAccountStatusDeleted
	default:
		return SoftUserAccountStatusActive
	}
}

// SoftUserAccountState — состояние самой учётной записи в конкретной системе.
// Хранится отдельно от полномочий и от статуса учётной записи в AD.
type SoftUserAccountState struct {
	Id              int64  `db:"id" json:"id,omitempty"`
	IdUserSoft      int64  `db:"id_user_software" json:"id_user_software,omitempty"`
	Status          string `db:"status" json:"status"`
	StatusChangedAt string `db:"status_changed_at" json:"status_changed_at,omitempty"`
	StatusChangedBy string `db:"status_changed_by" json:"status_changed_by,omitempty"`
	StatusReason    string `db:"status_reason" json:"status_reason,omitempty"`
	Source          string `db:"source" json:"source,omitempty"`
	LastSyncAt      string `db:"last_sync_at" json:"last_sync_at,omitempty"`
}

// SoftUserPermission — отдельное полномочие пользователя на систему.
// У каждого полномочия свой срок действия, признак отправленного оповещения
// и номер заявки GLPI.
type SoftUserPermission struct {
	Id           int64  `db:"id" json:"id"`
	IdUserSoft   int64  `db:"id_user_software" json:"id_user_software,omitempty"`
	Name         string `db:"name" json:"name"`
	EndDate      string `db:"enddate" json:"enddate,omitempty"`
	Sended       bool   `db:"sended" json:"sended"`
	GLPITicketID string `db:"glpi_ticket_id" json:"glpi_ticket_id,omitempty"`
}

// SoftUserPermissionEOL — строка для рассылки оповещений об окончании полномочий.
type SoftUserPermissionEOL struct {
	PermissionId   int64  `db:"permission_id"`
	IdUserSoftware int64  `db:"id_user_software"`
	IdSoft         int    `db:"id_soft"`
	Name           string `db:"user_name"`
	Login          string `db:"user_login"`
	Fio            string `db:"fio"`
	Mail           string `db:"mail"`
	PermissionName string `db:"permission_name"`
	EndDate        string `db:"enddate"`
}

type SoftUser struct {
	Id       int64  `db:"id" json:"id"`
	IdSoft   int    `db:"id_soft" json:"id_soft"`
	SoftName string `db:"soft_name" json:"soft_name,omitempty"`
	Name     string `db:"user_name" json:"name"`
	Login    string `db:"user_login" json:"login,omitempty"`
	Comment  string `db:"user_comment" json:"comment,omitempty"`
	Fio      string `db:"fio" json:"fio,omitempty"`
	External bool   `db:"external" json:"external"`
	Mail     string `db:"mail" json:"mail,omitempty"`
	// Устаревшее поле уровня связи «пользователь — система».
	// Оставлено для совместимости; актуальный номер заявки хранится
	// в каждом SoftUserPermission.
	GLPITicketID string                 `db:"glpi_ticket_id" json:"glpi_ticket_id,omitempty"`
	Editor       string                 `db:"editor" json:"editor"`
	LastChanges  string                 `db:"last_changes" json:"last_changes"`
	Permissions  []SoftUserPermission   `db:"-" json:"permissions"`
	AccountState *SoftUserAccountState  `db:"-" json:"account_state"`
	Propertys    map[string]interface{} `json:"props"`
	Groups       []SoftwareGroup        `json:"groups"`
	GroupNames   string                 `json:"group_names"`
}
