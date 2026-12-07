-- +goose Up
CREATE TABLE public.permissions (
    id uuid NOT NULL PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    code text NOT NULL UNIQUE,
    "group" text,
    description text
);


CREATE TABLE public.roles (
    id uuid NOT NULL PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    name text NOT NULL UNIQUE,
    description text
);

CREATE TABLE public.role_permissions (
    role_id uuid NOT NULL REFERENCES public.roles(id) ON DELETE CASCADE,
    permission_id uuid NOT NULL  REFERENCES public.permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE public.users (
    id uuid NOT NULL PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    username text NOT NULL UNIQUE,
    email text UNIQUE,
    full_name text,
    password text NOT NULL,
    last_login_at timestamp with time zone,
    token_version bigint DEFAULT 0 NOT NULL,
    role_id uuid REFERENCES public.roles(id) ON DELETE SET NULL
);
CREATE INDEX idx_users_deleted_at ON public.users(deleted_at);
CREATE INDEX idx_users_full_name ON public.users(full_name);



-- +goose Down

DROP TABLE users;
DROP TABLE role_permissions;
DROP TABLE roles;
DROP TABLE permissions;