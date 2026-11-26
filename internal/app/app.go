package app

import (
	"fmt"

	"gorm.io/gorm"
	cookies_service "justcallmesu.com/golang-base/internal/api/cookies"
	"justcallmesu.com/golang-base/internal/api/middleware"
	role_repository "justcallmesu.com/golang-base/internal/app/repositories/role"
	user_repository "justcallmesu.com/golang-base/internal/app/repositories/user"
	auth_service "justcallmesu.com/golang-base/internal/app/services/auth"
	navigation_menu_service "justcallmesu.com/golang-base/internal/app/services/navigation-menu"
	role_service "justcallmesu.com/golang-base/internal/app/services/role"
	tokens "justcallmesu.com/golang-base/internal/app/services/token"
	user_service "justcallmesu.com/golang-base/internal/app/services/user"
)

type Services struct {
	CookieService         *cookies_service.Service
	AuthService           *auth_service.Service
	JWTService            *tokens.Service
	NavigationMenuService *navigation_menu_service.Service

	UserService *user_service.Service

	RoleService *role_service.Service
}

type Repositories struct {
	UserRepository *user_repository.Repository
	RoleRepository *role_repository.Repository
}

type Middlewares struct {
	AuthMiddleware *middleware.AuthMiddleware
}

func NewRepositories(database *gorm.DB) *Repositories {
	userRepository := user_repository.NewRepository(database)
	roleRepository := role_repository.NewRepository(database)

	return &Repositories{
		UserRepository: userRepository,
		RoleRepository: roleRepository,
	}
}

func NewServices(Repositories *Repositories) (*Services, error) {
	cookieService, err := cookies_service.NewService()
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie service: %w", err)
	}

	jwtService, err := tokens.NewService()
	if err != nil {
		return nil, fmt.Errorf("failed to create JWT service: %w", err)
	}

	navigationMenuService := navigation_menu_service.NewService()
	authService := auth_service.NewService(Repositories.UserRepository, jwtService, navigationMenuService)

	// User Service
	userService := user_service.NewService(Repositories.UserRepository, Repositories.RoleRepository)

	// Role Service
	roleService := role_service.NewService(Repositories.RoleRepository, Repositories.UserRepository)

	return &Services{
		CookieService:         cookieService,
		AuthService:           authService,
		JWTService:            jwtService,
		NavigationMenuService: navigationMenuService,
		UserService:           userService,
		RoleService:           roleService,
	}, nil
}

func NewMiddlewares(Services *Services) *Middlewares {

	return &Middlewares{
		AuthMiddleware: middleware.NewAuthMiddleware(Services.AuthService, Services.JWTService, Services.CookieService),
	}
}
