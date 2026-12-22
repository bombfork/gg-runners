package pools

import (
	"os"
	"regexp"
	"strings"

	"github.com/bombfork/gh-token-go/ghtoken"
)

const redacted = "[REDACTED]"

// Shorter values are left alone: replacing them would mangle unrelated text.
const minSecretLen = 8

var secretPatterns = []*regexp.Regexp{
	// PEM block, or everything after a BEGIN line when the END line is missing.
	regexp.MustCompile(`-----BEGIN [A-Z0-9 ]+-----(?s:.*?)(?:-----END [A-Z0-9 ]+-----|$)`),
	// JWT.
	regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`),
	// GitHub tokens.
	regexp.MustCompile(`\b(?:gh[pousr]_|github_pat_)[A-Za-z0-9_]+`),
}

// redactSecrets returns the text of err without any credential the token
// provider reads from the environment, and without anything shaped like a
// private key, a JWT or a GitHub token.
func redactSecrets(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	for _, name := range []string{
		ghtoken.DefaultGhTokenProviderCfg.AppPemKeyVarName,
		ghtoken.DefaultGhTokenProviderCfg.PatVarName,
		"GITHUB_TOKEN",
		"GH_TOKEN",
	} {
		secret := os.Getenv(name)
		if len(secret) < minSecretLen {
			continue
		}
		msg = strings.ReplaceAll(msg, secret, redacted)
		if trimmed := strings.TrimSpace(secret); len(trimmed) >= minSecretLen {
			msg = strings.ReplaceAll(msg, trimmed, redacted)
		}
	}
	for _, pattern := range secretPatterns {
		msg = pattern.ReplaceAllString(msg, redacted)
	}
	return msg
}
