-- Run inside a transaction.
CREATE TABLE IF NOT EXISTS employees (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name text NOT NULL,
    last_name text NOT NULL,
    middle_name text NOT NULL DEFAULT '',
    sex text NOT NULL DEFAULT '',
    birth_date date,
    phone text NOT NULL DEFAULT '',
    about text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint UNIQUE REFERENCES employees,
    email text NOT NULL UNIQUE CHECK (email = lower(email)),
    password_hash text NOT NULL,
    role text NOT NULL CHECK (role IN ('employee', 'hr', 'admin')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'blocked')),
    session_version bigint NOT NULL DEFAULT 1,
    registration_wait interval CHECK (registration_wait >= interval '0')
);

CREATE TABLE IF NOT EXISTS invitations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL UNIQUE REFERENCES employees,
    email text NOT NULL UNIQUE,
    token_hash text NOT NULL UNIQUE,
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS departments (
    code text PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS positions (
    code text PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS grades (
    code text PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS assignments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL REFERENCES employees,
    department_code text NOT NULL REFERENCES departments,
    position_code text NOT NULL REFERENCES positions,
    grade_code text NOT NULL REFERENCES grades,
    salary numeric(15, 2) NOT NULL CHECK (salary >= 0),
    start_date date NOT NULL,
    end_date date CHECK (end_date > start_date)
);

CREATE UNIQUE INDEX IF NOT EXISTS assignments_open ON assignments(employee_id) WHERE end_date IS NULL;

CREATE INDEX IF NOT EXISTS assignments_history ON assignments(employee_id,start_date DESC);

CREATE TABLE IF NOT EXISTS documents (
    employee_id bigint NOT NULL REFERENCES employees ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('passport', 'snils', 'medical-policy')),
    number text NOT NULL,
    series text NOT NULL DEFAULT '',
    issued_by text NOT NULL DEFAULT '',
    issued_on date,
    PRIMARY KEY (employee_id, kind),
    UNIQUE (kind, series, number)
);
