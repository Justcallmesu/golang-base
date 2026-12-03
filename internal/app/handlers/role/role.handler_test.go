package role_handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"justcallmesu.com/golang-base/internal/api/middleware"
	role_dto "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type fakeRoleService struct {
	serviceCalled        bool
	serviceRoleID        types.UUID
	serviceCurrentRoleID types.UUID
	serviceRole          *models.Role
	serviceError         error
}

func (fake *fakeRoleService) GetAllRoles(context context.Context, queryParams *role_dto.RoleQueryDto) (*types.PaginatedResponse[models.Role], error) {
	return nil, nil
}

func (fake *fakeRoleService) GetRoleByID(context context.Context, roleID types.UUID) (*models.Role, error) {
	fake.serviceCalled = true
	fake.serviceRoleID = roleID

	return fake.serviceRole, fake.serviceError
}

func (fake *fakeRoleService) CreateRole(context context.Context, createRoleDto *role_dto.CreateRoleDto) (*models.Role, error) {
	fake.serviceCalled = true
	return fake.serviceRole, fake.serviceError
}

func (fake *fakeRoleService) UpdateRole(context context.Context, updateRoleDto *role_dto.UpdateRoleDto, roleID types.UUID) (*models.Role, error) {
	fake.serviceCalled = true
	fake.serviceRoleID = roleID
	return fake.serviceRole, fake.serviceError
}

func (fake *fakeRoleService) UpdateRolePermissions(context context.Context, roleID, currentUserID types.UUID, permissionIDs []string) (*models.Role, error) {
	fake.serviceCalled = true
	fake.serviceRoleID = roleID
	fake.serviceCurrentRoleID = currentUserID
	return fake.serviceRole, fake.serviceError
}

func (fake *fakeRoleService) DeleteRole(context context.Context, roleID, currentUserID types.UUID) error {
	fake.serviceCalled = true
	fake.serviceRoleID = roleID
	return fake.serviceError
}

func TestGetRole(test *testing.T) {
	gin.SetMode(gin.TestMode)
	targetRoleID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate targetRoleID: %v", err)
		return
	}

	testCases := []struct {
		name           string
		path           string
		serviceRole    *models.Role
		serviceError   error
		expectedStatus int
		expectCalled   bool
	}{
		{name: "success", path: "/roles/" + targetRoleID.String(), serviceRole: &models.Role{Name: "Test"}, serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "role not found", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.NotFound("Not Found"), expectedStatus: http.StatusNotFound, expectCalled: true},
		{name: "invalid uuid", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad UUID"), expectedStatus: http.StatusBadRequest, expectCalled: true},
		{name: "id is empty uuid", path: "/roles/" + uuid.Nil.String(), serviceRole: nil, serviceError: apperror.BadRequest("Invalid UUID"), expectedStatus: http.StatusBadRequest, expectCalled: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {

			fake := &fakeRoleService{serviceRole: testCase.serviceRole, serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.GET("/roles/:id", handler.GetRoleById)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, testCase.path, nil))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the role ID is invalid, but it was called")
				}
				return
			}

			if fake.serviceRoleID != targetRoleID {
				test.Errorf("Expected getRoleByID to be %s, got %s", targetRoleID, fake.serviceRoleID)
			}
		})
	}

}

func TestCreateRole(test *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
	}{
		{name: "success", path: "/roles", serviceError: nil, expectedStatus: http.StatusCreated, expectCalled: true, body: `{"name": "Test"}`},
		{name: "empty body", path: "/roles", serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: true, body: `{}`},
		{name: "short name ", path: "/roles", serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "T"}`},
		{name: "long name", path: "/roles", serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "` + string(make([]byte, 51)) + `"}`},
		{name: "long description", path: "/roles", serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "Test", "description": "` + string(make([]byte, 256)) + `"}`},
		{name: "duplicate name", path: "/roles", serviceError: apperror.Conflict("Duplicate name"), expectedStatus: http.StatusConflict, expectCalled: true, body: `{"name": "Test"}`},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {

			fake := &fakeRoleService{serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.POST("/roles", handler.CreateRole)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, testCase.path, strings.NewReader(testCase.body)))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the request body is invalid, but it was called")
				}
				return
			}

		})
	}
}

func TestUpdateRole(test *testing.T) {
	targetRoleID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate targetRoleID: %v", err)
		return
	}

	currentRoleID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate currentRoleID: %v", err)
		return
	}

	testCases := []struct {
		name           string
		path           string
		serviceRole    *models.Role
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
	}{
		{name: "success", path: "/roles/" + targetRoleID.String(), serviceRole: &models.Role{Name: "Updated"}, serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true, body: `{"name": "Updated"}`},
		{name: "role not found", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.NotFound("Not Found"), expectedStatus: http.StatusNotFound, expectCalled: true, body: `{"name": "Updated"}`},
		{name: "invalid uuid", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad UUID"), expectedStatus: http.StatusBadRequest, expectCalled: true, body: `{"name": "Updated"}`},
		{name: "id is empty uuid", path: "/roles/" + uuid.Nil.String(), serviceRole: nil, serviceError: apperror.BadRequest("Invalid UUID"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "Updated"}`},
		{name: "empty body", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: true, body: `{}`},
		{name: "short name ", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "T"}`},
		{name: "long name", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "` + string(make([]byte, 51)) + `"}`},
		{name: "long description", path: "/roles/" + targetRoleID.String(), serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"name": "Updated", "description": "` + string(make([]byte, 256)) + `"}`},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {

			fake := &fakeRoleService{serviceRole: testCase.serviceRole, serviceError: testCase.serviceError, serviceCurrentRoleID: currentRoleID}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(c *gin.Context) {
				c.Set(utils.UserDataKey, &types.JWTClaims{
					UserID: currentRoleID,
				})
				c.Next()
			})
			router.PATCH("/roles/:id", handler.UpdateRole)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPatch, testCase.path, strings.NewReader(testCase.body)))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the request body is invalid, but it was called")
				}
				return
			}

			if fake.serviceRoleID != targetRoleID {
				test.Errorf("Expected updateRole to be %s, got %s", targetRoleID, fake.serviceRoleID)
			}

			if fake.serviceCurrentRoleID != currentRoleID {
				test.Errorf("Expected currentRoleID to be %s, got %s", currentRoleID, fake.serviceCurrentRoleID)
			}

		})
	}
}

func TestUpdateRolePermissions(test *testing.T) {
	gin.SetMode(gin.TestMode)

	targetRoleID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate targetRoleID: %v", err)
		return
	}

	currentRoleID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate currentRoleID: %v", err)
		return
	}

	testCases := []struct {
		name           string
		path           string
		serviceRole    *models.Role
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
	}{
		{name: "success", path: "/roles/" + targetRoleID.String() + "/permissions", serviceRole: &models.Role{Name: "Updated"}, serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true, body: fmt.Sprintf(`{"permissionIds": ["%v"]}`, uuid.NewString())},
		{name: "role not found", path: "/roles/" + targetRoleID.String() + "/permissions", serviceRole: nil, serviceError: apperror.NotFound("Not Found"), expectedStatus: http.StatusNotFound, expectCalled: true, body: fmt.Sprintf(`{"permissionIds": ["%v"]}`, uuid.NewString())},
		{name: "invalid uuid", path: "/roles/" + targetRoleID.String() + "/permissions", serviceRole: nil, serviceError: apperror.BadRequest("Bad UUID"), expectedStatus: http.StatusBadRequest, expectCalled: true, body: fmt.Sprintf(`{"permissionIds": ["%v"]}`, uuid.NewString())},
		{name: "id is empty uuid", path: "/roles/" + uuid.Nil.String() + "/permissions", serviceRole: nil, serviceError: apperror.BadRequest("Invalid UUID"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{"permissionIds": []}`},
		{name: "empty body", path: "/roles/" + targetRoleID.String() + "/permissions", serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: false, body: `{}`},
		{name: "empty permissionIds array", path: "/roles/" + targetRoleID.String() + "/permissions", serviceRole: nil, serviceError: apperror.BadRequest("Bad request"), expectedStatus: http.StatusBadRequest, expectCalled: true, body: `{"permissionIds": []}`},
	}

	for _, testCase := range testCases {

		test.Run(testCase.name, func(test *testing.T) {
			fake := &fakeRoleService{serviceRole: testCase.serviceRole, serviceError: testCase.serviceError, serviceCurrentRoleID: currentRoleID}

			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(c *gin.Context) {
				c.Set(utils.UserDataKey, &types.JWTClaims{
					UserID: currentRoleID,
				})
				c.Next()
			})
			router.PUT("/roles/:id/permissions", handler.UpdateRolePermissions)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, testCase.path, strings.NewReader(testCase.body)))

			test.Log(recorder.Body)

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the request body is invalid, but it was called")
				}
				return
			}

			if fake.serviceRoleID != targetRoleID {
				test.Errorf("Expected updateRolePermissions to be %s, got %s", targetRoleID, fake.serviceRoleID)
			}

			if fake.serviceCurrentRoleID != currentRoleID {
				test.Errorf("Expected currentRoleID to be %s, got %s", currentRoleID, fake.serviceCurrentRoleID)
			}
		})

	}
}

func TestDeleteRole(test *testing.T) {
	gin.SetMode(gin.TestMode)

	targetRoleID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate targetRoleID: %v", err)
		return
	}

	currentRoleID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate currentRoleID: %v", err)
		return
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
	}{
		{name: "success", path: "/roles/" + targetRoleID.String(), serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "role not found", path: "/roles/" + targetRoleID.String(), serviceError: apperror.NotFound("Not Found"), expectedStatus: http.StatusNotFound, expectCalled: true},
		{name: "invalid uuid", path: "/roles/" + targetRoleID.String(), serviceError: apperror.BadRequest("Bad UUID"), expectedStatus: http.StatusBadRequest, expectCalled: true},
		{name: "id is empty uuid", path: "/roles/" + uuid.Nil.String(), serviceError: apperror.BadRequest("Invalid UUID"), expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "cannot delete own role", path: "/roles/" + targetRoleID.String(), serviceError: apperror.BadRequest("Cannot delete own role"), expectedStatus: http.StatusBadRequest, expectCalled: true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {

			fake := &fakeRoleService{serviceError: testCase.serviceError, serviceCurrentRoleID: currentRoleID}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(c *gin.Context) {
				c.Set(utils.UserDataKey, &types.JWTClaims{
					UserID: currentRoleID,
				})
				c.Next()
			})
			router.DELETE("/roles/:id", handler.DeleteRole)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, testCase.path, nil))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the role ID is invalid, but it was called")
				}
				return
			}

			if fake.serviceRoleID != targetRoleID {
				test.Errorf("Expected deleteRole to be %s, got %s", targetRoleID, fake.serviceRoleID)
			}

			if fake.serviceCurrentRoleID != currentRoleID {
				test.Errorf("Expected currentRoleID to be %s, got %s", currentRoleID, fake.serviceCurrentRoleID)
			}
		})
	}
}
