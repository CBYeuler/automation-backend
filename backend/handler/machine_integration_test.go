package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CBYeuler/automation-backend/backend/handler"
	"github.com/CBYeuler/automation-backend/backend/internal/testutil"
	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/repository"
	"github.com/CBYeuler/automation-backend/backend/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func integrationRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db := testutil.Database(t)
	h := handler.NewMachineHandler(service.NewMachineService(repository.NewMachineRepository(db)))
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/machines", h.CreateMachine)
	r.GET("/api/v1/machines", h.GetMachines)
	r.GET("/api/v1/machines/:id", h.GetMachineByID)
	r.PUT("/api/v1/machines/:id", h.UpdateMachine)
	r.DELETE("/api/v1/machines/:id", h.DeleteMachine)
	return r, db
}

func request(t *testing.T, r http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, status, w.Code, w.Body.String())
	return w
}

func TestMachineHTTPIntegrationCRUD(t *testing.T) {
	r, db := integrationRouter(t)
	w := request(t, r, "GET", "/api/v1/machines", "", 200)
	require.JSONEq(t, "[]", w.Body.String())
	w = request(t, r, "POST", "/api/v1/machines", `{"name":"Press","status":"Idle","config_json":"{}"}`, 201)
	var created models.Machine
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.NotZero(t, created.ID)
	path := fmt.Sprintf("/api/v1/machines/%d", created.ID)
	var persisted models.Machine
	require.NoError(t, db.First(&persisted, created.ID).Error)
	require.Equal(t, "Press", persisted.Name)
	w = request(t, r, "GET", path, "", 200)
	var fetched models.Machine
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &fetched))
	require.Equal(t, created.ID, fetched.ID)
	w = request(t, r, "GET", "/api/v1/machines", "", 200)
	var list []models.Machine
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 1)
	w = request(t, r, "PUT", path, `{"ID":999,"name":"Updated","status":"Running","config_json":"{\"speed\":3}"}`, 200)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &fetched))
	require.Equal(t, created.ID, fetched.ID)
	require.NoError(t, db.First(&persisted, created.ID).Error)
	require.Equal(t, "Updated", persisted.Name)
	require.Equal(t, models.StatusRunning, persisted.Status)
	require.JSONEq(t, `{"speed":3}`, persisted.ConfigJSON)
	w = request(t, r, "DELETE", path, "", 204)
	require.Empty(t, w.Body.String())
	require.ErrorIs(t, db.First(&models.Machine{}, created.ID).Error, gorm.ErrRecordNotFound)
	request(t, r, "GET", path, "", 404)
	w = request(t, r, "GET", "/api/v1/machines", "", 200)
	require.JSONEq(t, "[]", w.Body.String())
}

func TestMachineHTTPIntegrationErrors(t *testing.T) {
	r, db := integrationRouter(t)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/api/v1/machines", `{`, 400},
		{"POST", "/api/v1/machines", `{}`, 400},
		{"GET", "/api/v1/machines/abc", "", 400},
		{"PUT", "/api/v1/machines/abc", `{"name":"x"}`, 400},
		{"DELETE", "/api/v1/machines/-1", "", 400},
		{"PUT", "/api/v1/machines/1", `{`, 400},
		{"GET", "/api/v1/machines/999", "", 404},
		{"PUT", "/api/v1/machines/999", `{"name":"x"}`, 404},
	} {
		t.Run(tc.method+tc.path+tc.body, func(t *testing.T) {
			w := request(t, r, tc.method, tc.path, tc.body, tc.status)
			var response map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			require.NotEmpty(t, response["error"])
		})
	}
	request(t, r, "POST", "/api/v1/machines", `{"name":"Unique"}`, 201)
	request(t, r, "POST", "/api/v1/machines", `{"name":"Unique"}`, 409)
	request(t, r, "POST", "/api/v1/machines", `{"name":"Second"}`, 201)
	request(t, r, "PUT", "/api/v1/machines/2", `{"name":"Unique"}`, 409)
	require.NoError(t, db.Migrator().DropTable(&models.Machine{}))
	request(t, r, "GET", "/api/v1/machines", "", 500)
	request(t, r, "DELETE", "/api/v1/machines/1", "", 500)
}

func TestMachineHTTPWritableFields(t *testing.T) {
	r, _ := integrationRouter(t)
	const path = "/api/v1/machines"
	request(t, r, "POST", path, `{"name":"Press","status":"broken"}`, 400)
	w := request(t, r, "POST", path, `{"ID":88,"name":"Press","simulated_runs":42}`, 201)
	require.NotContains(t, w.Body.String(), "DeletedAt")
	require.Contains(t, w.Body.String(), `"status":"Offline"`)
	request(t, r, "PUT", path+"/1", `{"name":"Press","status":""}`, 400)
	request(t, r, "PUT", path+"/1", `{"name":"Press","status":null}`, 400)
	request(t, r, "PUT", path+"/1", `{"name":"Press","status":"Idle"}`, 200)
	w = request(t, r, "PUT", path+"/1", `{"name":"New","simulated_runs":99}`, 200)
	require.Contains(t, w.Body.String(), `"status":"Idle"`)
	require.Contains(t, w.Body.String(), `"simulated_runs":0`)
}
