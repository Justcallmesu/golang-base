package app

import (
	"gorm.io/gorm"
	cookiesservice "justcallmesu.com/golang-base/internal/api/cookies"
	"justcallmesu.com/golang-base/internal/api/middleware"
	permissionrepository "justcallmesu.com/golang-base/internal/app/repositories/permission"
	rolerepository "justcallmesu.com/golang-base/internal/app/repositories/role"
	userrepository "justcallmesu.com/golang-base/internal/app/repositories/user"
	authservice "justcallmesu.com/golang-base/internal/app/services/auth"
	navigationmenuservice "justcallmesu.com/golang-base/internal/app/services/navigation-menu"
	permissionservice "justcallmesu.com/golang-base/internal/app/services/permission"
	roleservice "justcallmesu.com/golang-base/internal/app/services/role"
	tokens "justcallmesu.com/golang-base/internal/app/services/token"
	userservice "justcallmesu.com/golang-base/internal/app/services/user"
	"justcallmesu.com/golang-base/internal/config"
)

type Services struct {
	CookieService         *cookiesservice.Service
	AuthService           *authservice.Service
	JWTService            *tokens.Service
	NavigationMenuService *navigationmenuservice.Service
	PermissionService     *permissionservice.Service

	UserService *userservice.Service

	RoleService *roleservice.Service
}

type Repositories struct {
	UserRepository       *userrepository.Repository
	RoleRepository       *rolerepository.Repository
	PermissionRepository *permissionrepository.Repository
}

type Middlewares struct {
	AuthMiddleware *middleware.AuthMiddleware
}

func NewRepositories(database *gorm.DB) *Repositories {
	userRepository := userrepository.NewRepository(database)
	roleRepository := rolerepository.NewRepository(database)
	permissionRepository := permissionrepository.NewRepository(database)

	return &Repositories{
		UserRepository:       userRepository,
		RoleRepository:       roleRepository,
		PermissionRepository: permissionRepository,
	}
}

func NewServices(Repositories *Repositories, configData *config.Config) (*Services, error) {
	cookieService := cookiesservice.NewService(configData.CookieConfig)

	jwtService := tokens.NewService(configData.JWTConfig)

	navigationMenuService := navigationmenuservice.NewService()
	authService := authservice.NewService(Repositories.UserRepository, jwtService, navigationMenuService)

	// User Service
	userService := userservice.NewService(Repositories.UserRepository, Repositories.RoleRepository)

	// Role Service
	roleService := roleservice.NewService(Repositories.RoleRepository, Repositories.UserRepository, Repositories.PermissionRepository)

	// Permission Service

	permissionService := permissionservice.NewService(Repositories.PermissionRepository)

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
