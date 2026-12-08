-- Foreign keys remove the ownership marker if a demo row is deleted through the UI.
CREATE SCHEMA IF NOT EXISTS hris_demo;
CREATE TABLE IF NOT EXISTS hris_demo.employees (
    id bigint PRIMARY KEY REFERENCES public.employees ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS hris_demo.users (
    id bigint PRIMARY KEY REFERENCES public.users ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS hris_demo.departments (
    code text PRIMARY KEY REFERENCES public.departments ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS hris_demo.positions (
    code text PRIMARY KEY REFERENCES public.positions ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS hris_demo.grades (
    code text PRIMARY KEY REFERENCES public.grades ON DELETE CASCADE
);
