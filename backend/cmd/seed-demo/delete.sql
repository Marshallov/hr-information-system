DELETE FROM invitations WHERE employee_id IN (SELECT id FROM hris_demo.employees);
DELETE FROM users WHERE id IN (SELECT id FROM hris_demo.users)
                     OR employee_id IN (SELECT id FROM hris_demo.employees);
DELETE FROM assignments WHERE employee_id IN (SELECT id FROM hris_demo.employees);
-- Documents and ownership markers are removed by ON DELETE CASCADE.
DELETE FROM employees WHERE id IN (SELECT id FROM hris_demo.employees);

DELETE FROM departments WHERE code IN (SELECT code FROM hris_demo.departments);
DELETE FROM positions WHERE code IN (SELECT code FROM hris_demo.positions);
DELETE FROM grades WHERE code IN (SELECT code FROM hris_demo.grades);
