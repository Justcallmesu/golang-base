package auth_handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/middleware"
	auth_dtos "justcallmesu.com/golang-base/internal/app/dtos/auth"
	cookie_dtos "justcallmesu.com/golang-base/internal/app/dtos/cookie"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type fakeAuthService struct {
	serviceCalled        bool
	serviceCurrentUserID types.UUID
	serviceUser          *models.User
	serviceError         error
	tokensToReturn       *cookie_dtos.TokenCookie
}

type fakeCookieService struct {
	generateCalled  bool
	resetCalled     bool
	generatedTokens *cookie_dtos.TokenCookie
}

func (f *fakeAuthService) ChangePassword(context context.Context, changePasswordDto *auth_dtos.ChangePassword, jwtClaims *types.JWTClaims) error {
	f.serviceCalled = true
	f.serviceCurrentUserID = jwtClaims.UserID
	return f.serviceError
}

func (f *fakeAuthService) Login(context context.Context, credentials *auth_dtos.LoginUser) (*cookie_dtos.TokenCookie, *models.User, *[]models.NavigationMenu, error) {
	f.serviceCalled = true
	return f.tokensToReturn, f.serviceUser, nil, f.serviceError
}

func (f *fakeAuthService) GetMe(context context.Context, jwtClaims *types.JWTClaims) (*models.User, *[]models.NavigationMenu, error) {
	f.serviceCalled = true
	f.serviceCurrentUserID = jwtClaims.UserID
	return f.serviceUser, nil, f.serviceError
}

func (f *fakeAuthService) Logout(context context.Context, userID types.UUID) error {
	f.serviceCalled = true
	f.serviceCurrentUserID = userID
	return f.serviceError
}

// Implement the cookieService interface for the fakeCookieService
func (f *fakeCookieService) GenerateTokenCookies(context *gin.Context, tokens *cookie_dtos.TokenCookie) {
	f.generateCalled = true
	f.generatedTokens = tokens
}

func (f *fakeCookieService) ResetTokenCookies(context *gin.Context) {
	f.resetCalled = true
}

func TestChangePassword(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentUserID, err := types.NewUUID()
	if err != nil {
		t.Fatalf("Failed to generate UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
		body           string
		setClaims      bool
	}{
		{name: "success", path: "/change-password", serviceError: nil, expectedStatus: 200, expectCalled: true, body: `{"oldPassword": "old_password","newPassword": "new_password"}`, setClaims: true},
		{name: "empty body", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: "", setClaims: true},
		{name: "invalid body", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: `{"oldPassword": "old_password"}`, setClaims: true},
		{name: "empty new password", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: `{"oldPassword": "old_password","newPassword": ""}`, setClaims: true},
		{name: "short new password", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: `{"oldPassword": "old_password","newPassword": "short"}`, setClaims: true},
		{name: "long new password", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: `{"oldPassword": "old_password","newPassword": "thisisaverylongpasswordthatexceedsthemaximumlengthof72charactersandshouldfailthevalidationcheck"}`, setClaims: true},
		{name: "empty old password", path: "/change-password", serviceError: nil, expectedStatus: 400, expectCalled: false, body: `{"oldPassword": "","newPassword": "new_password"}`, setClaims: true},
		{name: "unauthorized", path: "/change-password", serviceError: apperror.Unauthorized("Unauthorized"), expectedStatus: http.StatusUnauthorized, expectCalled: true, body: `{"oldPassword": "old_password","newPassword": "new_password"}`, setClaims: true},
		{name: "no claims", path: "/change-password", serviceError: nil, expectedStatus: http.StatusInternalServerError, expectCalled: false, body: `{"oldPassword": "old_password","newPassword": "new_password"}`, setClaims: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeAuthService{
				serviceError: testCase.serviceError,
			}
			fakeCookieService := &fakeCookieService{}
			handler := NewAuthHandler(fake, fakeCookieService)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(context *gin.Context) {
				if testCase.setClaims {
					context.Set(utils.UserDataKey, &types.JWTClaims{UserID: currentUserID})
				}
				context.Next()
			})
			router.PATCH("/change-password", handler.ChangePassword)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPatch, testCase.path, strings.NewReader(testCase.body))
			request.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				t.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if testCase.expectedStatus == http.StatusBadRequest && !strings.Contains(recorder.Body.String(), `"success":false`) {
				t.Errorf("Expected response body to contain success:false for bad request, got %s", recorder.Body.String())
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					t.Errorf("service should not be called when invalid body")
				}
				return
			}

			if fake.serviceCurrentUserID != currentUserID {
				t.Errorf("Expected service to be called with userID %s, got %s", currentUserID, fake.serviceCurrentUserID)
			}

		})
	}
}

func TestLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name                 string
		path                 string
		serviceError         error
		serviceUser          *models.User
		expectedStatus       int
		expectCalled         bool
		expectGenerateCalled bool
		body                 string
		tokensToReturn       *cookie_dtos.TokenCookie
	}{
		{name: "success", path: "/login", serviceError: nil, serviceUser: &models.User{Username: "testuser"}, expectedStatus: 201, expectCalled: true, expectGenerateCalled: true, body: `{"username": "testuser","password": "password"}`, tokensToReturn: &cookie_dtos.TokenCookie{AccessToken: "access_token", RefreshToken: "refresh_token"}},
		{name: "empty body", path: "/login", serviceError: nil, serviceUser: nil, expectedStatus: 400, expectCalled: false, expectGenerateCalled: false, body: ""},
		{name: "invalid body", path: "/login", serviceError: nil, serviceUser: nil, expectedStatus: 400, expectCalled: false, expectGenerateCalled: false, body: `{"username": "testuser"}`},
		{name: "invalid credentials", path: "/login", serviceError: apperror.Unauthorized("Wrong username or password"), serviceUser: nil, expectedStatus: http.StatusUnauthorized, expectCalled: true, expectGenerateCalled: false, body: `{"username": "testuser","password": "wrongpassword"}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeAuthService{
				serviceError:   testCase.serviceError,
				tokensToReturn: testCase.tokensToReturn,
			}
			fakeCookieService := &fakeCookieService{}
			handler := NewAuthHandler(fake, fakeCookieService)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.POST("/login", handler.Login)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, testCase.path, strings.NewReader(testCase.body))
			request.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				t.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					t.Errorf("service should not be called when invalid body")
				}
				return
			}

			if !testCase.expectGenerateCalled {
				if fakeCookieService.generateCalled {
					t.Errorf("cookie service should not be called when login fails")
				}
				return
			}

			if !fakeCookieService.generateCalled {
				t.Errorf("cookies should be set on successful login")
			}

			if fakeCookieService.generatedTokens != testCase.tokensToReturn {
				t.Errorf("cookie service should be called with the correct access token on successful login")
			}
		})
	}
}

func TestMe(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentUserID, err := types.NewUUID()
	if err != nil {
		t.Fatalf("Failed to generate UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		serviceUser    *models.User
		expectedStatus int
		expectCalled   bool
		setClaims      bool
	}{
		{name: "success", path: "/me", serviceError: nil, serviceUser: &models.User{Username: "testuser"}, expectedStatus: 200, expectCalled: true, setClaims: true},
		{name: "user not found", path: "/me", serviceError: apperror.NotFound("User not found"), serviceUser: nil, expectedStatus: 404, expectCalled: true, setClaims: true},
		{name: "unauthorized", path: "/me", serviceError: apperror.Unauthorized("Unauthorized"), serviceUser: nil, expectedStatus: http.StatusUnauthorized, expectCalled: true, setClaims: true},
		{name: "no claims", path: "/me", serviceError: nil, serviceUser: nil, expectedStatus: http.StatusInternalServerError, expectCalled: false, setClaims: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeAuthService{
				serviceError: testCase.serviceError,
				serviceUser:  testCase.serviceUser,
			}
			fakeCookieService := &fakeCookieService{}
			handler := NewAuthHandler(fake, fakeCookieService)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(context *gin.Context) {
				if testCase.setClaims {
					context.Set(utils.UserDataKey, &types.JWTClaims{UserID: currentUserID})
				}
				context.Next()
			})
			router.GET("/me", handler.Me)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, testCase.path, nil)

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				t.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					t.Errorf("service should not be called when invalid body")
				}
				return
			}

			if fake.serviceCurrentUserID != currentUserID {
				t.Errorf("Expected service to be called with userID %s, got %s", currentUserID, fake.serviceCurrentUserID)
			}
		})
	}
}

func TestLogout(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentUserID, err := types.NewUUID()
	if err != nil {
		t.Fatalf("Failed to generate UUID: %v", err)
	}

	testCases := []struct {
		name           string
		path           string
		serviceError   error
		expectedStatus int
		expectCalled   bool
		setClaims      bool
	}{
		{name: "success", path: "/logout", serviceError: nil, expectedStatus: http.StatusAccepted, expectCalled: true, setClaims: true},
		{name: "unauthorized", path: "/logout", serviceError: apperror.Unauthorized("Unauthorized"), expectedStatus: http.StatusUnauthorized, expectCalled: true, setClaims: true},
		{name: "no claims", path: "/logout", serviceError: nil, expectedStatus: http.StatusInternalServerError, expectCalled: false, setClaims: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeAuthService{
				serviceError: testCase.serviceError,
			}
			fakeCookieService := &fakeCookieService{}
			handler := NewAuthHandler(fake, fakeCookieService)

			router := gin.New()
			router.Use(middleware.ErrorHandler())
			router.Use(func(context *gin.Context) {
				if testCase.setClaims {
					context.Set(utils.UserDataKey, &types.JWTClaims{UserID: currentUserID})
				}
				context.Next()
			})
			router.POST("/logout", handler.Logout)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, testCase.path, nil)

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.expectedStatus {
				t.Errorf("Expected status %d, got %d", testCase.expectedStatus, recorder.Code)
			}

			if !testCase.expectCalled {
				if fake.serviceCalled {
					t.Errorf("service should not be called when invalid body")
				}
				return
			}

			if fake.serviceCurrentUserID != currentUserID {
				t.Errorf("Expected service to be called with userID %s, got %s", currentUserID, fake.serviceCurrentUserID)
			}

			if fake.serviceError == nil && !fakeCookieService.resetCalled {
				t.Errorf("Expected cookie service to reset cookies on successful logout")
			}

			if fake.serviceError != nil && fakeCookieService.resetCalled {
				t.Errorf("Expected cookie service not to reset cookies on failed logout")
			}
		})
	}
}
