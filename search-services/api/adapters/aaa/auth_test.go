package aaa

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	testUser = "admin"
	testPass = "pass"
)

func setupEnv(t *testing.T) {
	t.Helper()

	oldUser, okUser := os.LookupEnv("ADMIN_USER")
	oldPass, okPass := os.LookupEnv("ADMIN_PASSWORD")

	t.Cleanup(func() {
		if okUser {
			require.NoError(t, os.Setenv("ADMIN_USER", oldUser))
		} else {
			require.NoError(t, os.Unsetenv("ADMIN_USER"))
		}

		if okPass {
			require.NoError(t, os.Setenv("ADMIN_PASSWORD", oldPass))
		} else {
			require.NoError(t, os.Unsetenv("ADMIN_PASSWORD"))
		}
	})

	require.NoError(t, os.Setenv("ADMIN_USER", testUser))
	require.NoError(t, os.Setenv("ADMIN_PASSWORD", testPass))
}

func TestNew_Success(t *testing.T) {
	setupEnv(t)

	a, err := New(time.Hour, slog.Default())
	require.NoError(t, err)
	require.NotNil(t, a)
}

func TestNew_NoEnv(t *testing.T) {
	_ = os.Unsetenv("ADMIN_USER")
	_ = os.Unsetenv("ADMIN_PASSWORD")

	_, err := New(time.Hour, slog.Default())
	require.Error(t, err)
}

func TestLogin_Success(t *testing.T) {
	setupEnv(t)

	a, _ := New(time.Hour, slog.Default())

	token, err := a.Login(testUser, testPass)
	require.NoError(t, err)
	require.NotEmpty(t, token)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	setupEnv(t)

	a, _ := New(time.Hour, slog.Default())

	_, err := a.Login(testUser, "wrong")
	require.Error(t, err)

	_, err = a.Login("wrong", testPass)
	require.Error(t, err)
}

func TestVerify_Success(t *testing.T) {
	setupEnv(t)

	a, _ := New(time.Hour, slog.Default())

	token, _ := a.Login(testUser, testPass)

	err := a.Verify(token)
	require.NoError(t, err)
}

func TestVerify_InvalidToken(t *testing.T) {
	a := AAA{}

	err := a.Verify("invalid.token.here")
	require.Error(t, err)
}

func TestVerify_WrongSignature(t *testing.T) {
	setupEnv(t)

	a, _ := New(time.Hour, slog.Default())

	token, _ := a.Login(testUser, testPass)

	// ломаем токен
	token += "corrupted"

	err := a.Verify(token)
	require.Error(t, err)
}

func TestVerify_ExpiredToken(t *testing.T) {
	setupEnv(t)

	a, _ := New(-time.Hour, slog.Default()) // уже просрочен

	token, _ := a.Login(testUser, testPass)

	err := a.Verify(token)
	require.Error(t, err)
}
