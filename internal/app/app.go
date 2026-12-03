package app

import (
	"gorm.io/gorm"
	cookies_service "justcallmesu.com/golang-base/internal/api/cookies"
	"justcallmesu.com/golang-base/internal/api/middleware"
	permission_repository "justcallmesu.com/golang-base/internal/app/repositories/permission"
	role_repository "justcallmesu.com/golang-base/internal/app/repositories/role"
	user_repository "justcallmesu.com/golang-base/internal/app/repositories/user"
	auth_service "justcallmesu.com/golang-base/internal/app/services/auth"
	navigation_menu_service "justcallmesu.com/golang-base/internal/app/services/navigation-menu"
	permission_service "justcallmesu.com/golang-base/internal/app/services/permission"
	role_service "justcallmesu.com/golang-base/internal/app/services/role"
	tokens "justcallmesu.com/golang-base/internal/app/services/token"
	user_service "justcallmesu.com/golang-base/internal/app/services/user"
	"justcallmesu.com/golang-base/internal/config"
)

type Services struct {
	CookieService         *cookies_service.Service
	AuthService           *auth_service.Service
	JWTService            *tokens.Service
	NavigationMenuService *navigation_menu_service.Service
	PermissionService     *permission_service.Service

	UserService *user_service.Service

	RoleService *role_service.Service
}

type Repositories struct {
	UserRepository       *user_repository.Repository
	RoleRepository       *role_repository.Repository
	PermissionRepository *permission_repository.Repository
}

type Middlewares struct {
	AuthMiddleware *middleware.AuthMiddleware
}

func NewRepositories(database *gorm.DB) *Repositories {
	userRepository := user_repository.NewRepository(database)
	roleRepository := role_repository.NewRepository(database)
	permissionRepository := permission_repository.NewRepository(database)

	return &Repositories{
		UserRepository:       userRepository,
		RoleRepository:       roleRepository,
		PermissionRepository: permissionRepository,
	}
}

func NewServices(Repositories *Repositories, configData *config.Config) (*Services, error) {
	cookieService := cookies_service.NewService(configData.CookieConfig)

	jwtService := tokens.NewService(configData.JWTConfig)

	navigationMenuService := navigation_menu_service.NewService()
	authService := auth_service.NewService(Repositories.UserRepository, jwtService, navigationMenuService)

	// User Service
	userService := user_service.NewService(Repositories.UserRepository, Repositories.RoleRepository)

	// Role Service
	roleService := role_service.NewService(Repositories.RoleRepository, Repositories.UserRepository, Repositories.PermissionRepository)

	// Permission Service

	permissionService := permission_service.NewService(Repositories.PermissionRepository)

	return &Services{
		CookieService:         cookieService,
		AuthService:           authService,
		JWTService:            jwtService,
		NavigationMenuService: navigationMenuService,
		UserService:           userService,
		RoleService:           roleService,
		PermissionService:     permissionService,
	}, nil
}

func NewMiddlewares(Services *Services) *Middlewares {

	return &Middlewares{
		AuthMiddleware: middleware.NewAuthMiddleware(Services.AuthService, Services.JWTService, Services.CookieService),
	}
}
