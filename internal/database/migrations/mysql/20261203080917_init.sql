-- +goose Up
CREATE TABLE permissions (
    id CHAR(36) NOT NULL PRIMARY KEY,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    code VARCHAR(100) NOT NULL UNIQUE,
    `group` text,
    description text
);


CREATE TABLE roles (
    id CHAR(36) NOT NULL PRIMARY KEY,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    name VARCHAR(100) NOT NULL UNIQUE,
    description text
);

CREATE TABLE role_permissions (
    role_id CHAR(36) NOT NULL,
    permission_id CHAR(36) NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

CREATE TABLE users (
    id CHAR(36) NOT NULL PRIMARY KEY,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    deleted_at DATETIME(3),
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(100) UNIQUE,
    full_name VARCHAR(255),
    password VARCHAR(100) NOT NULL,
    last_login_at DATETIME(3),
    token_version bigint DEFAULT 0 NOT NULL,
    role_id CHAR(36),

    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE SET NULL
);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
CREATE INDEX idx_users_full_name ON users(full_name);



-- +goose Down

DROP TABLE users;
DROP TABLE role_permissions;
DROP TABLE roles;
DROP TABLE permissions;