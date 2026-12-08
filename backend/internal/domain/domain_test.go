package domain

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestActiveStatus(t *testing.T) {
	for _, status := range []UserStatus{UserStatusActive, UserStatusBlocked, ""} {
		require.Equal(t, status == UserStatusActive, User{Status: status}.IsActive())
	}
}
func TestProblemPreservesCategory(t *testing.T) {
	err := Explain(Conflict, "overlapping dates")
	require.EqualError(t, err, "overlapping dates")
	require.ErrorIs(t, err, Conflict)
}
