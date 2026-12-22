package pools

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func generatePemKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := log.Writer()
	log.SetOutput(buf)
	t.Cleanup(func() { log.SetOutput(previous) })
	return buf
}

func assertNoKeyMaterial(t *testing.T, output, pemKey string) {
	t.Helper()
	assert.NotContains(t, output, "PRIVATE KEY")
	for _, line := range strings.Split(strings.TrimSpace(pemKey), "\n") {
		assert.NotContains(t, output, line)
	}
}

func TestInitPoolsFromConfig_TokenProviderFailure_DoesNotLogPrivateKey(t *testing.T) {
	resetPools()
	pemKey := generatePemKey(t)

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer api.Close()

	t.Setenv("GH_TKN_APP_ID", "1234")
	t.Setenv("GH_TKN_APP_INST_ID", "5678")
	t.Setenv("GH_TKN_APP_PRIVATE_KEY", pemKey)
	t.Setenv("GH_TKN_API_URL", api.URL)

	logs := captureLogs(t)
	fatalCalls := 0
	previousFatalf := fatalf
	fatalf = func(format string, args ...any) {
		fatalCalls++
		log.Printf(format, args...)
	}
	t.Cleanup(func() { fatalf = previousFatalf })

	InitPoolsFromConfig()

	assert.Equal(t, 1, fatalCalls)
	assert.Equal(t, 0, Len())
	assert.Contains(t, logs.String(), "Failed to create token provider")
	assertNoKeyMaterial(t, logs.String(), pemKey)
}

func TestPoolGetToken_Failure_DoesNotLogSecrets(t *testing.T) {
	pemKey := generatePemKey(t)
	logs := captureLogs(t)

	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("", fmt.Errorf("could not refresh token: pemKey=%s, apiUrl=https://api.github.com", pemKey))
	p := &PoolImpl{name: "test-pool", tokenProvider: tokenProvider}

	assert.Equal(t, "", p.GetToken())
	assert.Contains(t, logs.String(), "Error getting token for pool test-pool")
	assert.Contains(t, logs.String(), "apiUrl=https://api.github.com")
	assertNoKeyMaterial(t, logs.String(), pemKey)
}

func TestRedactSecrets(t *testing.T) {
	pemKey := generatePemKey(t)
	pemLines := strings.Split(strings.TrimSpace(pemKey), "\n")
	truncatedPem := strings.Join(pemLines[:len(pemLines)/2], "\n")
	jwt := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOjEyMzR9.c2lnbmF0dXJl"

	t.Setenv("GH_TKN", "an-opaque-token-value")
	t.Setenv("GH_TOKEN", "short")

	tests := []struct {
		name     string
		err      error
		expected string
		absent   []string
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: "",
		},
		{
			name:     "nothing to redact",
			err:      errors.New("appId=1234, installationId=5678, apiUrl=https://api.github.com"),
			expected: "appId=1234, installationId=5678, apiUrl=https://api.github.com",
		},
		{
			name:     "pem block between fields",
			err:      fmt.Errorf("appId=1234, pemKey=%s, apiUrl=https://api.github.com", pemKey),
			expected: "appId=1234, pemKey=[REDACTED]\n, apiUrl=https://api.github.com",
			absent:   pemLines,
		},
		{
			name:     "pem block without end line",
			err:      fmt.Errorf("pemKey=%s", truncatedPem),
			expected: "pemKey=[REDACTED]",
			absent:   pemLines[:len(pemLines)/2],
		},
		{
			name:     "jwt",
			err:      fmt.Errorf("request failed with Authorization: Bearer %s", jwt),
			expected: "request failed with Authorization: Bearer [REDACTED]",
		},
		{
			name:     "github tokens",
			err:      errors.New("bad credentials: ghp_abcDEF123, ghs_abcDEF123, github_pat_abc_DEF123"),
			expected: "bad credentials: [REDACTED], [REDACTED], [REDACTED]",
		},
		{
			name:     "token set in the environment",
			err:      errors.New("token an-opaque-token-value was rejected"),
			expected: "token [REDACTED] was rejected",
		},
		{
			name:     "short environment value is not replaced",
			err:      errors.New("response too short"),
			expected: "response too short",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := redactSecrets(tt.err)
			assert.Equal(t, tt.expected, actual)
			for _, s := range tt.absent {
				assert.NotContains(t, actual, s)
			}
		})
	}
}
