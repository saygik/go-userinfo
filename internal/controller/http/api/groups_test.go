package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/saygik/go-userinfo/internal/entity"
)

type groupsStubUseCase struct {
	UseCase
	groups []entity.IdName
	users  []entity.GLPIGroupUser
}

func (s *groupsStubUseCase) GetGLPIUserGroupsByLogin(login string) ([]entity.IdName, error) {
	return s.groups, nil
}

func (s *groupsStubUseCase) GetGLPIGroupUsers(groupID int) ([]entity.GLPIGroupUser, error) {
	return s.users, nil
}

func newGroupsTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := &Handler{
		rtr: router,
		rg:  router.Group("/api"),
		uc: &groupsStubUseCase{
			groups: []entity.IdName{{Id: 1, Name: "Группа 1"}},
			users: []entity.GLPIGroupUser{
				{Login: "ivanov", DisplayName: "Иванов Иван"},
				{Login: "petrov"},
			},
		},
		allowedApi: []string{"secret-key"},
	}
	h.NewGlpiRouterGroup()
	return router
}

func performGroupsRequest(router *gin.Engine, path, apiKey string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if apiKey != "" {
		req.Header.Set("X-Api-Key", apiKey)
	}
	router.ServeHTTP(rec, req)
	return rec
}

func TestGLPIUserGroupsByLogin(t *testing.T) {
	router := newGroupsTestRouter()

	t.Run("without api key", func(t *testing.T) {
		rec := performGroupsRequest(router, "/api/glpi/user/ivanov/groups", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("with api key", func(t *testing.T) {
		rec := performGroupsRequest(router, "/api/glpi/user/ivanov/groups", "secret-key")
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got struct {
			Data []entity.IdName `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(got.Data) != 1 || got.Data[0].Id != 1 || got.Data[0].Name != "Группа 1" {
			t.Fatalf("got %#v", got.Data)
		}
	})
}

func TestGLPIGroupUsers(t *testing.T) {
	router := newGroupsTestRouter()

	t.Run("without api key", func(t *testing.T) {
		rec := performGroupsRequest(router, "/api/glpi/group/5/users", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("with api key", func(t *testing.T) {
		rec := performGroupsRequest(router, "/api/glpi/group/5/users", "secret-key")
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got struct {
			Data []entity.GLPIGroupUser `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(got.Data) != 2 || got.Data[0].Login != "ivanov" || got.Data[0].DisplayName != "Иванов Иван" || got.Data[1].Login != "petrov" || got.Data[1].DisplayName != "" {
			t.Fatalf("got %#v", got.Data)
		}
		if strings.Contains(rec.Body.String(), `"displayName":""`) {
			t.Fatalf("empty displayName must be omitted: %s", rec.Body.String())
		}
	})

	t.Run("invalid group id", func(t *testing.T) {
		rec := performGroupsRequest(router, "/api/glpi/group/abc/users", "secret-key")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}
