-- Serialize document writes with changes to the employee's date of birth.
CREATE FUNCTION hris_first_issue_date(birth date, kind text) RETURNS date
LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT CASE WHEN kind = 'passport' THEN (birth + interval '14 years')::date ELSE birth END
$$;

CREATE FUNCTION hris_check_document_date() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    birth date;
BEGIN
    IF NEW.issued_on IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT birth_date INTO birth FROM employees WHERE id = NEW.employee_id FOR UPDATE;
    IF birth IS NULL OR NEW.issued_on < hris_first_issue_date(birth, NEW.kind)
       OR NEW.issued_on > (now() AT TIME ZONE 'UTC')::date THEN
        RAISE EXCEPTION 'Invalid issue date' USING ERRCODE = '23514', CONSTRAINT = 'hris_document_date';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER check_document_date BEFORE INSERT OR UPDATE ON documents
FOR EACH ROW EXECUTE FUNCTION hris_check_document_date();

CREATE FUNCTION hris_check_birth_date() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    today date := (now() AT TIME ZONE 'UTC')::date;
BEGIN
    IF NEW.birth_date <= (today - interval '101 years')::date
       OR NEW.birth_date > (today - interval '16 years')::date THEN
        RAISE EXCEPTION 'Invalid employee age' USING ERRCODE = '23514', CONSTRAINT = 'hris_employee_age';
    END IF;
    IF TG_OP = 'UPDATE' AND EXISTS (
        SELECT FROM documents WHERE employee_id = NEW.id AND issued_on IS NOT NULL
          AND (NEW.birth_date IS NULL OR issued_on < hris_first_issue_date(NEW.birth_date, kind))
    ) THEN
        RAISE EXCEPTION 'Birth date conflicts with document' USING ERRCODE = '23514', CONSTRAINT = 'hris_birth_document_date';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER check_initial_birth_date BEFORE INSERT ON employees
FOR EACH ROW EXECUTE FUNCTION hris_check_birth_date();

CREATE TRIGGER check_changed_birth_date BEFORE UPDATE OF birth_date ON employees
FOR EACH ROW WHEN (OLD.birth_date IS DISTINCT FROM NEW.birth_date)
EXECUTE FUNCTION hris_check_birth_date();
