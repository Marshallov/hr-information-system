-- Executed inside a single transaction. Generated IDs are captured locally.
WITH added AS (
 INSERT INTO departments(code,name) VALUES
 ('LAB-IT','Разработка'), ('LAB-OPS','Операционный отдел'), ('LAB-HR','Отдел кадров')
 RETURNING code
) INSERT INTO hris_demo.departments SELECT code FROM added;
WITH added AS (
 INSERT INTO positions(code,name) VALUES
 ('LAB-DEV','Разработчик'), ('LAB-SPEC','Специалист'), ('LAB-LEAD','Руководитель группы')
 RETURNING code
) INSERT INTO hris_demo.positions SELECT code FROM added;
WITH added AS (
 INSERT INTO grades(code,name) VALUES
 ('LAB-JR','Начальный'), ('LAB-MID','Средний'), ('LAB-SR','Старший')
 RETURNING code
) INSERT INTO hris_demo.grades SELECT code FROM added;

DO $$
DECLARE
 hr bigint; employee bigint; former bigint; candidate bigint;
 first_names text[] := ARRAY['Лев','Ирина','Антон','Вера','Никита','Ольга'];
 last_names text[] := ARRAY['Ветров','Зорина','Рябов','Соколова','Мельников','Светлова',
 'Елисеев','Лукина','Орлов','Савина','Поляков','Громова','Никитин','Лескова',
 'Яров','Кирова','Миронов','Берегова'];
 person bigint;
BEGIN
 INSERT INTO employees(first_name,last_name,birth_date,about) VALUES
 ('Мария','Демина','1991-04-18','Демонстрационная карточка кадровика') RETURNING id INTO hr;
  INSERT INTO hris_demo.employees VALUES (hr);
 INSERT INTO employees(first_name,last_name,birth_date,about) VALUES
 ('Анна','Ветрова','1996-09-10','Демонстрационная карточка с переводом и документами') RETURNING id INTO employee;
  INSERT INTO hris_demo.employees VALUES (employee);
 INSERT INTO employees(first_name,last_name,about) VALUES
 ('Илья','Маяков','Демонстрационная карточка уволенного сотрудника') RETURNING id INTO former;
  INSERT INTO hris_demo.employees VALUES (former);
 INSERT INTO employees(first_name,last_name,about) VALUES
 ('Нина','Речная','Демонстрационная карточка с приглашением') RETURNING id INTO candidate;
  INSERT INTO hris_demo.employees VALUES (candidate);
 INSERT INTO employees(first_name,last_name,about) VALUES
 ('Ян','Пробный','Свободная демонстрационная карточка для проверки удаления') RETURNING id INTO person;
 INSERT INTO hris_demo.employees VALUES (person);

 WITH added AS (
 INSERT INTO users(employee_id,email,password_hash,role,status)
 SELECT id,email,current_setting('demo.password_hash'),role,status FROM (VALUES
 (NULL::bigint,'admin@lab.example.test','admin','active'),
 (hr,'hr@lab.example.test','hr','active'),
 (employee,'employee@lab.example.test','employee','active'),
 (former,'blocked@lab.example.test','employee','blocked')) AS u(id,email,role,status) RETURNING users.id
 ) INSERT INTO hris_demo.users SELECT id FROM added;

 INSERT INTO assignments(employee_id,department_code,position_code,grade_code,salary,start_date,end_date) VALUES
 (hr,'LAB-HR','LAB-SPEC','LAB-SR',110000,'2023-01-10',NULL),
 (employee,'LAB-OPS','LAB-SPEC','LAB-JR',65000,'2024-02-01','2025-03-01'),
 (employee,'LAB-IT','LAB-DEV','LAB-MID',120000,'2025-03-01',NULL),
 (former,'LAB-OPS','LAB-LEAD','LAB-SR',135000,'2023-06-01','2025-05-16');

 INSERT INTO documents(employee_id,kind,series,number,issued_by,issued_on) VALUES
 (employee,'passport','LAB','LAB-P001','Учебный отдел','2010-10-15'),
 (employee,'snils','','LAB-S001','','2010-10-16'),
 (employee,'medical-policy','','LAB-M001','','2010-11-12');
 INSERT INTO invitations(employee_id,email,token_hash,expires_at) VALUES
 (candidate,'invite@lab.example.test',current_setting('demo.token_hash'),now()+interval '24 hours');

 -- More than one default page (20 rows) for sorting, filtering and pagination.
 FOR i IN 1..array_length(last_names,1) LOOP
  INSERT INTO employees(first_name,last_name,about) VALUES
  (first_names[1+(i-1)%6],last_names[i],'Демонстрационный реестр') RETURNING id INTO person;
  INSERT INTO hris_demo.employees VALUES (person);
  INSERT INTO assignments(employee_id,department_code,position_code,grade_code,salary,start_date)
  VALUES(person,CASE WHEN i%2=0 THEN 'LAB-IT' ELSE 'LAB-OPS' END,
   CASE WHEN i%2=0 THEN 'LAB-DEV' ELSE 'LAB-SPEC' END,'LAB-MID',70000+1500*i,date '2025-06-01'+i);
 END LOOP;
END $$;
