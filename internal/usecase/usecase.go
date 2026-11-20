package usecase

import (
	"time"

	"github.com/saygik/go-userinfo/internal/entity"
	"github.com/sirupsen/logrus"
)

type Repository interface {
	ComputerLocalAdminsAudit(string, []string, bool) error
	ComputerLocalAdminsGet(bool) ([]entity.LocalAdmins, error)
	UpdateComputerLocalAdmins(string, string, string) error
	GetDomainAccess(string) ([]entity.DomainAccess, error) // user_domain_access
	GetSections(string) ([]entity.IdNameDescription, error)

	GetAppRoles() ([]entity.IdNameDescription, error)
	GetAppSections() ([]entity.IdNameDescription, error)
	GetUserRoles(string) ([]entity.IdNameDescription, error)

	GetAppResources() ([]entity.IdName, error)
	GetDomainUsersIP(string) ([]entity.UserIPComputer, error)
	GetComputerRMS(string) ([]entity.ComputerRMS, error)
	GetDomainUsersAvatars(string) ([]entity.IdNameAvatar, error)
	GetUserResourceAccess(string, string) (int, error)

	//	GetUserRole(string) []entity.IdNameDescription
	SetUserRole(string, int) error
	GetUserGroups(string) ([]entity.IdName, error)
	GetUserRole(string, int) (entity.IdNameDescription, error)
	AddUserRole(string, int) (*entity.IdNameDescription, error)
	AddUserDomainRole(string, string, string) (*entity.DomainAccess, string, error)
	DelUserDomainRole(string, string) error
	AddUserSection(string, string) (*entity.IdNameDescription, error)
	DelUserSection(string, string) error
	DelUserRole(string, int) error
	GetUserAvatar(string) (string, error)
	GetCurrentUserResources(string) ([]entity.AppResource, error)
	GetUserSoftwares(string) ([]entity.IdName, error)
	GetUserSoftwaresByFio(string) ([]int64, error)
	GetUserActivity(string) ([]entity.UserActivity, error)
	AddOneUserSoftware(entity.SoftwareForm) error
	AddOneSoftwareUser(entity.SoftUser, string, string) (entity.SoftUser, error)
	UpdateOneSoftwareUser(entity.SoftUser, string, string) (entity.SoftUser, error)
	DelOneUserSoftware(string) error
	SetOneUserSoftwarePermissionSended(int64) error
	GetOrgCodes() ([]entity.OrgWithCodes, error)
	GetSoftwareUsers(int) ([]entity.SoftUser, error)
	GetSoftwaresUsers() ([]entity.SoftUser, error)
	GetUserSoftwareByID(int64) (entity.SoftUser, error)
	GetSoftwareUsersEOL() ([]entity.SoftUserPermissionEOL, error)
	GetSoftwareMailTemplate(int64) (entity.SoftwareMailTemplate, bool, error)
	SaveSoftwareMailTemplate(int64, string, string, string) error
	DeleteSoftwareMailTemplate(int64) error
	SetUserAvatar(string, string) error
	SetUserIp(entity.UserActivityForm) (string, error)
	GetSchedule(int) (entity.Schedule, error)
	GetSchedules() ([]entity.Schedule, error)
	GetScheduleUsers(int, int) ([]entity.IdName, error)
	GetScheduleUserGroups(int, string) ([]entity.IdNameType, error)
	GetScheduleUserAvailableGroups(string, string, bool) ([]entity.IdNameType, error)
	GetScheduleAccessRows(int) ([]entity.ScheduleAccessUserRow, []entity.ScheduleAccessGroupRow, error)
	AddSchedule(entity.ScheduleForm) (int, error)
	UpdateSchedule(int, entity.ScheduleForm) error
	DeleteSchedule(int) error

	GetScheduleTasks(int) ([]entity.ScheduleTask, error)
	GetScheduleTasksNotifications(string) ([]entity.ScheduleTask, error)
	AddScheduleTask(entity.ScheduleTask) (entity.ScheduleTask, error)
	UpdateScheduleTask(entity.ScheduleTask) error
	UpdateScheduleTaskNotification(int) error
	UpdateScheduleTaskDisableMattermost(int) error
	SaveScheduleTaskMattermostLink(entity.ScheduleTaskMattermostLink) error
	GetScheduleTaskMattermostLink(int64) (entity.ScheduleTaskMattermostLink, error)
	MarkScheduleTaskMattermostReminderSent(int64) error
	MarkScheduleTaskMattermostClosed(int64, string, string) error
	DelScheduleTask(int) error
	GetOneDelegateMailBoxes(string) ([]entity.MailBoxDelegates, error)
	GetUserGlpiTrackingGroups(string) ([]entity.Id, error)
	GetComputerByDomain(string) ([]entity.DomainComputer, error)

	// Панель администратора
	GetAllUserRoles() ([]entity.AdminUserRoleRow, error)
	GetAllUserDomainAccess() ([]entity.AdminUserDomainAccessRow, error)
	GetAllUserSections() ([]entity.AdminUserSectionRow, error)
	CountUserSoftwares() (int, error)
	DeleteAllUserRights(string) error
	AddPermissionAudit(string, string, string, string, string) error
	GetPermissionAudits(int) ([]entity.PermissionAudit, error)
	AddUserSoftwareAudit(string, string, entity.SoftUser, string, string) error
	GetUserSoftwareAudits(int) ([]entity.UserSoftwareAudit, error)
	Ping() error
}
type Redis interface {
	ClearAllDomainsUsers()
	AddKeyFieldValue(string, string, []byte) error
	AddKeyValue(string, interface{}, time.Duration) error
	GetKeyValue(string) (string, error)
	GetKeyFieldsValue(string, []string) ([]interface{}, error)
	GetKeyFieldAll(string) (map[string]string, error)
	GetKeyFieldValue(string, string) (string, error)
	DelKeyField(string, string) error
	Delete(string) error
	Rename(oldKey, newKey string) error
	Unlink(keys ...string) (int64, error)
	Ping() error
}
type IUTM interface {
	List() []entity.IutmCategoryList
}
type AD interface {
	DomainList() []entity.DomainList
	GetDomainAdminsGLPI(string) int
	GetDomainMattermostLogChannel(string) string
	GetDomainGLPIOrganization(string) string
	GetMattermostLogChannelsByPrefix(string) []string
	GetDomainRMSPort(string) int
	GetDomainUsers(string) ([]map[string]any, error)
	GetDomainComputers(string) ([]map[string]any, error)
	GetDomainInternetGroups(string) entity.ADInternetGroups
	GetDomainInternetGroupsDN(string) entity.ADInternetGroupsDN
	GetDomainServiceGroups(string) []string
	IsDomainExist(string) bool
	Authenticate(string, entity.LoginForm) (bool, map[string]string, error)
	GetGroupUsers(string, string) ([]map[string]any, error)
	GetUser(string, string) (map[string]any, error)
	AddUserGroup(string, string, string) error
	DelUserGroup(string, string, string) error
}

type GLPI interface {
	GetComputersTickets(string) (map[string][]entity.IdName, error)
	GetAllRMSSoftwares(string) ([]entity.ComputerRMS, error)
	GetComputersAgents(string) (map[string]entity.GLPI_Computer_Agent, error)
	GetComputersTags(string) (map[string]string, error)
	GetComputersArhs(string) (map[string]string, error)
	GetUserByName(string) (entity.GLPIUser, error)
	GetUserById(int) (entity.GLPIUser, error)
	GetUserProfiles(int) ([]entity.GLPIUserProfile, error)
	GetEntities() ([]entity.GLPIEntity, error)
	GetComputersByEntities([]int) ([]entity.GLPIComputer, error)
	GetUserGroups(int) ([]entity.IdName, error)
	GetGroups() ([]entity.IdName, error)
	GetAllSoftwares() ([]entity.Software, error)
	GetSoftware(int) (entity.Software, error)
	GetSoftwareJournal(int) ([]entity.SoftwareJournal, error)
	GetTicketsNonClosed() ([]entity.GLPI_Ticket, error)
	GetTicketsNonClosedFromIniciator(int) ([]entity.GLPI_Ticket, error)
	GetSoftwaresAdmins() ([]entity.SoftwareAdmins, error)
	GetSoftwareAdmins(int) ([]entity.SoftwareAdmins, error)
	GetUsers() ([]entity.GLPIUserShort, error)
	GetGroupUsers(int) ([]entity.IdName, error)
	GetUserGroupsListByName(string) string
	GetTicket(string) (entity.GLPI_Ticket, error)
	GetTicketReport(string) (entity.GLPI_Ticket_Report, error)
	GetGLPITicketSolutionTemplates(string) ([]entity.GLPI_Ticket_Profile, error)
	GetTicketUsers(string) (users []entity.GLPIUser, err error)
	GetTicketGroupForCurrentUser(string, int) ([]entity.GLPIGroup, error)
	GetTicketGroupExecutors(string) (entity.IdName, error)
	GetGroupUsersFio(int) ([]entity.IdNameFio, error)
	GetTicketWorks(string) ([]entity.GLPI_Work, error)
	GetTicketComments(string) ([]entity.GLPI_Work, error)
	GetTicketSolutions(string) ([]entity.GLPI_Work, error)
	GetTicketSoft(string) ([]entity.GLPI_Object, error)
	GetTicketServers(string) ([]entity.GLPI_Object, error)
	GetTicketStorages(string) ([]entity.GLPI_Object, error)
	GetTicketNetworkEquipment(string) ([]entity.GLPI_Object, error)
	GetTicketProblems(string) ([]entity.GLPI_Problem, error)
	GetProblemWorks(string) ([]entity.GLPI_Work, error)
	GetProblemTickets(string) ([]entity.GLPI_Otkaz, error)
	GetOtkazes(string, string) ([]entity.GLPI_Otkaz, error)
	GetProblems(string, string) ([]entity.GLPI_Problem, error)
	GetProblem(string) (entity.GLPI_Problem, error)
	GetProblemUsers(string) (users []entity.GLPIUser, err error)
	GetProblemGroups(string) ([]entity.IdName, error)
	GetProblemGroupForCurrentUser(string, int) ([]entity.GLPIGroup, error)
	GetStatTickets() ([]entity.GLPITicketsStats, error)
	GetStatFailures() ([]entity.GLPITicketsStats, error)
	GetStatPeriodRegionDayCounts(string, string, int) ([]entity.RegionsDayStats, error)
	GetStatTicketsDays(string, string) ([]entity.GLPITicketsStats, error)
	GetStatTop10Performers(string, string) ([]entity.GLPIStatsTop10, error)
	GetStatTop10Iniciators(string, string) ([]entity.GLPIStatsTop10, error)
	GetStatTop10Groups(string, string) ([]entity.GLPIStatsTop10, error)
	GetStatPeriodTicketsCounts(string, string) ([]entity.GLPIStatsCounts, error)
	GetStatPeriodRequestTypes(string, string) ([]entity.GLPIStatsTop10, error)
	GetStatRegions(string, string) ([]entity.GLPIRegionsStats, error)
	GetStatPeriodOrgTreemap(string, string) ([]entity.TreemapData, error)
	GetHRPTickets() ([]entity.GLPI_Ticket, error)
	GetHRPTicketsTest() ([]entity.GLPI_Ticket, error)
	SetHRPTicket(int) error
	GetUserApiTokenByName(string) (entity.IdName, error)
	GetTicketsInExecutionGroups(string) ([]entity.GLPI_Ticket, error)
	GetUserTrackingGroups(string) ([]entity.IdName, error)
	GetGroupMattermostChannel(int) (string, string, int, error)
}

type Mattermost interface {
	GetUsers() ([]entity.MattermostUserWithSessions, error)
	GetUserById(string) (*entity.MattermostUser, error)
	GetUsersWithSessions() (err error)
	IntegrationAllowedHosts() []string
	SendPostHRP(string, entity.HRPUser) (err error)
	SendPost(string, string, string, string, string, string, bool) (err error)
	SendPostHRPSoft(string, entity.HRPUser, string, string, int) (string, error)
	SendPostSimple(string, string) error
	ReplyPost(string, string, string) error
	UpdatePostStatus(string, string, string) error
}
type GlpiApi interface {
	CreateTicket(entity.NewTicketInputForm) (int, error)
	CreateComment(entity.NewCommentInputForm) (int, error)
	CreateSolution(entity.NewCommentInputForm) (int, error)
	AddTicketUser(entity.GLPITicketUserInputForm) (int, error)
}

type WebClient interface {
	AddWebhook(data entity.WebhookPayload) error
	Log() error
}

type UseCase struct {
	repo      Repository
	redis     Redis
	ad        AD
	glpi      GLPI
	matt      Mattermost
	glpiApi   GlpiApi
	webClient WebClient
	log       *logrus.Logger
	iutm      IUTM
}

func New(r Repository, redis Redis, adRepo AD, glpiRepo GLPI, iutmRepo IUTM, matt Mattermost, glpiApi GlpiApi, webClient WebClient, log *logrus.Logger) *UseCase {
	return &UseCase{
		repo:      r,
		redis:     redis,
		ad:        adRepo,
		glpi:      glpiRepo,
		iutm:      iutmRepo,
		matt:      matt,
		glpiApi:   glpiApi,
		webClient: webClient,
		log:       log,
	}
}
