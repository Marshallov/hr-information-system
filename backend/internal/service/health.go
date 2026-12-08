package service

import "context"

type HealthProbe interface {
	Ready(context.Context) error
}

type Health struct {
	database HealthProbe
	sessions HealthProbe
}

func NewHealth(database, sessions HealthProbe) *Health {
	return &Health{database: database, sessions: sessions}
}

func (s *Health) Ready(ctx context.Context) error {
	if err := s.database.Ready(ctx); err != nil {
		return err
	}
	return s.sessions.Ready(ctx)
}
