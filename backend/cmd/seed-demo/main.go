package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"hr-information-system/internal/config"
)

//go:embed metadata.sql
var metadata string

//go:embed records.sql
var records string

//go:embed delete.sql
var cleanup string

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	action := "create"
	if len(args) == 1 {
		action = args[0]
	}
	if len(args) > 1 || (action != "create" && action != "delete" && action != "-reset-password") {
		return errors.New("использование: seed-demo [create | delete | -reset-password]")
	}
	cfg := config.MustLoad()
	host, _, err := net.SplitHostPort(cfg.PsqlDB.Address)
	composeDB := os.Getenv("HRIS_COMPOSE") == "true" && cfg.PsqlDB.Address == "postgres:5432"
	if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback() && !composeDB) {
		return errors.New("команда предназначена для локальной PostgreSQL")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, cfg.DBConnString())
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	var message string
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(76102009)"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET LOCAL search_path TO public"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, metadata); err != nil {
			return err
		}
		switch action {
		case "delete":
			_, err := tx.Exec(ctx, cleanup)
			var dbErr *pgconn.PgError
			if errors.As(err, &dbErr) && dbErr.Code == "23503" {
				return errors.New("удаление отменено: тестовый справочник используется вне набора; проверьте связанные назначения")
			}
			message = "Очистка тестового набора завершена."
			return err
		case "-reset-password":
			message = "Пароль тестовых профилей обновлён."
			return resetPassword(ctx, tx)
		default:
			var err error
			message, err = create(ctx, tx)
			return err
		}
	})
	if err == nil {
		fmt.Println(message)
	}
	return err
}

func hashPassword(password string) (string, error) {
	if len(password) < 10 || len(password) > 72 {
		return "", errors.New("длина DEMO_PASSWORD должна быть от 10 до 72 байт")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func create(ctx context.Context, tx pgx.Tx) (string, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM hris_demo.users UNION ALL SELECT 1 FROM hris_demo.employees
 UNION ALL SELECT 1 FROM hris_demo.departments UNION ALL SELECT 1 FROM hris_demo.positions UNION ALL SELECT 1 FROM hris_demo.grades)`).Scan(&exists); err != nil {
		return "", err
	}
	if exists {
		return "Набор уже загружен. Для пересоздания выполните seed-demo delete, затем seed-demo create.", nil
	}

	password := os.Getenv("DEMO_PASSWORD")
	generated := password == ""
	if generated {
		password = rand.Text()
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", err
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(random[:])
	digest := sha256.Sum256([]byte(token))
	if _, err := tx.Exec(ctx, "SELECT set_config('demo.password_hash',$1,true),set_config('demo.token_hash',$2,true)", hash, hex.EncodeToString(digest[:])); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, records); err != nil {
		return "", err
	}
	message := "Созданы 23 карточки и аккаунты {admin,hr,employee,blocked}@lab.example.test."
	if generated {
		message += "\nПароль: " + password
	}
	return message + "\nКод для invite@lab.example.test (24 часа): " + token, nil
}

func resetPassword(ctx context.Context, tx pgx.Tx) error {
	hash, err := hashPassword(os.Getenv("DEMO_PASSWORD"))
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE users SET password_hash=$1, session_version=session_version+1
 WHERE id IN (SELECT id FROM hris_demo.users)`, hash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 4 {
		return errors.New("для смены пароля необходимы четыре исходных тестовых аккаунта")
	}
	return nil
}
