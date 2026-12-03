package user_handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/middleware"
	user_dtos "justcallmesu.com/golang-base/internal/app/dtos/user"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type fakeUserService struct {
	serviceCalled        bool
	serviceUserID        types.UUID
	serviceCurrentUserID types.UUID
	serviceUser          *models.User
	serviceError         error
}

func (*fakeUserService) GetAllUsers(context context.Context, queryParams *user_dtos.UserQueryDto) (*types.PaginatedResponse[models.User], error) {
	return nil, nil
}

func (fake *fakeUserService) CreateUser(context context.Context, createUserDto *user_dtos.CreateUserDto) (*models.User, error) {
	fake.serviceCalled = true

	return &models.User{
		Username: createUserDto.Username,
	}, fake.serviceError
}

func (fake *fakeUserService) UpdateUser(context context.Context, updateUserDto *user_dtos.UpdateUserDto, userID, currentUserID types.UUID) (*models.User, error) {
	fake.serviceCalled = true
	fake.serviceUserID = userID
	fake.serviceCurrentUserID = currentUserID
	return fake.serviceUser, fake.serviceError
}

func (fake *fakeUserService) DeleteUser(context context.Context, userID, currentUserID types.UUID) error {
	fake.serviceCalled = true
	fake.serviceUserID = userID
	fake.serviceCurrentUserID = currentUserID
	return fake.serviceError
}

func (fake *fakeUserService) GetUserByID(context context.Context, userID types.UUID) (*models.User, error) {
	fake.serviceCalled = true
	fake.serviceUserID = userID
	return fake.serviceUser, fake.serviceError
}

func TestDeleteUser(test *testing.T) {
	gin.SetMode(gin.TestMode)
	currentUserID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate current user UUID: %v", err)
	}

	targetUserID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate target user UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
	}{
		{name: "success", path: "/users/" + targetUserID.String(), serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "failure - cannot delete self", path: "/users/" + targetUserID.String(), serviceError: apperror.BadRequest("cannot delete your own account"), expectedStatus: http.StatusBadRequest, expectCalled: true},
		{name: "user not found", path: "/users/" + targetUserID.String(), serviceError: apperror.NotFound("user not found"), expectedStatus: http.StatusNotFound, expectCalled: true},
		{name: "id is not a valid uuid", path: "/users/invalid-uuid", serviceError: nil, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "id is an empty uuid", path: "/users/00000000-0000-0000-0000-000000000000", serviceError: nil, expectedStatus: http.StatusBadRequest, expectCalled: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			fake := &fakeUserService{serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(context *gin.Context) {
				context.Set(utils.UserDataKey, &types.JWTClaims{UserID: currentUserID})
				context.Next()
			})
			router.DELETE("/users/:id", handler.DeleteUser)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, testCase.path, nil))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if testCase.path == "/users/invalid-uuid" || testCase.path == "/users/00000000-0000-0000-0000-000000000000" {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the user ID is invalid, but it was called")
				}
				return
			}

			if fake.serviceUserID != targetUserID {
				test.Errorf("Expected deleteUserID to be %s, got %s", targetUserID, fake.serviceUserID)
			}

			if fake.serviceCurrentUserID != currentUserID {
				test.Errorf("handler passed currentUserID %v, want %v (the logged in user)", fake.serviceCurrentUserID, currentUserID)
			}
		})
	}

}

func TestGetUserByID(test *testing.T) {
	gin.SetMode(gin.TestMode)

	targetUserID, err := types.NewUUID()

	if err != nil {
		test.Fatalf("Failed to generate target user UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceUser    *models.User
		serviceError   error
		expectedStatus int
		expectCalled   bool
	}{
		{name: "success", path: "/users/" + targetUserID.String(), serviceUser: &models.User{Username: "Test"}, serviceError: nil, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "user not found", path: "/users/" + targetUserID.String(), serviceUser: nil, serviceError: apperror.NotFound("user not found"), expectedStatus: http.StatusNotFound, expectCalled: true},
		{name: "id is not a valid uuid", path: "/users/invalid-uuid", serviceUser: nil, serviceError: nil, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "id is an empty uuid", path: "/users/00000000-0000-0000-0000-000000000000", serviceUser: nil, serviceError: nil, expectedStatus: http.StatusBadRequest, expectCalled: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			fake := &fakeUserService{serviceUser: testCase.serviceUser, serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.GET("/users/:id", handler.GetUserById)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, testCase.path, nil))

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}
			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the user ID is invalid, but it was called")
				}
				return
			}

			if fake.serviceUserID != targetUserID {
				test.Errorf("Expected getUserID to be %s, got %s", targetUserID, fake.serviceUserID)
			}
		})
	}
}

func TestUpdateUser(test *testing.T) {
	gin.SetMode(gin.TestMode)

	targetUserID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate target user UUID: %v", err)
	}

	currentUserID, err := types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate current user UUID: %v", err)
	}

	validBody := `{"username":"UpdatedUsername"}`
	testCases := []struct {
		name           string
		path           string
		serviceUser    *models.User
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
	}{
		{name: "success", path: "/users/" + targetUserID.String(), body: validBody, serviceUser: &models.User{Username: "UpdatedUsername"}, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "empty object is a valid no-op PATCH", path: "/users/" + targetUserID.String(), body: `{}`, serviceUser: &models.User{}, expectedStatus: http.StatusOK, expectCalled: true},
		{name: "user not found", path: "/users/" + targetUserID.String(), body: validBody, serviceError: apperror.NotFound("user not found"), expectedStatus: http.StatusNotFound, expectCalled: true},
		{name: "service refuses own role change", path: "/users/" + targetUserID.String(), body: validBody, serviceError: apperror.BadRequest("cannot change role of the user itself"), expectedStatus: http.StatusBadRequest, expectCalled: true},
		{name: "id is not a valid uuid", path: "/users/invalid-uuid", body: validBody, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "username too short", path: "/users/" + targetUserID.String(), body: `{"username":"ab"}`, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "malformed json", path: "/users/" + targetUserID.String(), body: `{"username":`, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "empty body", path: "/users/" + targetUserID.String(), body: "", expectedStatus: http.StatusBadRequest, expectCalled: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			fake := &fakeUserService{serviceUser: testCase.serviceUser, serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(context *gin.Context) {
				context.Set(utils.UserDataKey, &types.JWTClaims{UserID: currentUserID})
				context.Next()
			})
			router.PATCH("/users/:id", handler.UpdateUser)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPatch, testCase.path, strings.NewReader(testCase.body))
			request.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				test.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					test.Errorf("service should not be called when the user ID is invalid or the request body is invalid, but it was called")
				}
				return
			}

			if fake.serviceUserID != targetUserID {
				test.Errorf("Expected updateUserID to be %s, got %s", targetUserID, fake.serviceUserID)
			}

			if fake.serviceCurrentUserID != currentUserID {
				test.Errorf("handler passed currentUserID %v, want %v (the logged in user)", fake.serviceCurrentUserID, currentUserID)
			}
		})
	}
}

func TestCreateUser(test *testing.T) {
	gin.SetMode(gin.TestMode)

	var roleId, err = types.NewUUID()
	if err != nil {
		test.Fatalf("Failed to generate role UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
	}{
		{name: "success", path: "/users", body: fmt.Sprintf(`{"username": "NewUser", "email":"test@gmail.com", "fullName":"Test", "password":"Password123!","roleId":"%v"}`, roleId), serviceError: nil, expectedStatus: http.StatusCreated, expectCalled: true},
		{name: "username too short", path: "/users", body: fmt.Sprintf(`{"username":"ab","password":"Password123!","fullName":"Test","roleId":"%v","email":"test@gmail.com"}`, roleId), expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "password too short", path: "/users", body: fmt.Sprintf(`{"username":"NewUser","password":"short","fullName":"Test","roleId":"%v","email":"test@gmail.com"}`, roleId), expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "malformed json", path: "/users", body: `{"username":`, expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "empty body", path: "/users", body: "", expectedStatus: http.StatusBadRequest, expectCalled: false},
		{name: "duplicate username", path: "/users", body: fmt.Sprintf(`{"username": "ExistingUser", "email":"test@gmail.com", "fullName":"Test", "password":"Password123!","roleId":"%v"}`, roleId), serviceError: apperror.Conflict("username already exists"), expectedStatus: http.StatusConflict, expectCalled: true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(t *testing.T) {
			fake := &fakeUserService{serviceError: testCase.serviceError}
			handler := NewHandler(fake)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.POST("/users", handler.CreateUser)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, testCase.path, strings.NewReader(testCase.body))
			request.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				t.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					t.Errorf("service should not be called when the request body is invalid, but it was called")
				}
				return
			}
		})

	}
}
