package providers

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bombfork/gh-token-go/internal/testutils"
)

func TestGhAppTokenProvider_GetToken_Success(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		if _, err := w.Write([]byte(`{"token":"mocked-token-value"}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer testServer.Close()

	provider := &ghAppTokenProviderImpl{
		pemKey:         testutils.FakeValidPemKey,
		appID:          12345,
		installationID: 67890,
		ghApiUrl:       testServer.URL,
	}

	token, err := provider.GetToken()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token != "mocked-token-value" {
		t.Errorf("expected token 'mocked-token-value', got %v", token)
	}
}

func TestGhAppTokenProvider_GetToken_FailureInvalidPemKey(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		if _, err := w.Write([]byte(`{"token":"mocked-token-value"}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer testServer.Close()

	provider := &ghAppTokenProviderImpl{
		pemKey:         "invalid-pem-key",
		appID:          12345,
		installationID: 67890,
		ghApiUrl:       testServer.URL,
	}

	_, err := provider.GetToken()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func assertNoSecret(t *testing.T, text string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		for _, line := range strings.Split(secret, "\n") {
			if line != "" && strings.Contains(text, line) {
				t.Fatalf("secret material %q found in %q", line, text)
			}
		}
	}
}

func TestNewGhAppTokenProvider_FailureDoesNotLeakSecrets(t *testing.T) {
	var bearer string
	forbidden := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bearer = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.WriteHeader(http.StatusForbidden)
		if _, err := w.Write([]byte(`{"error":"Forbidden"}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer forbidden.Close()

	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()

	const invalidKey = "-----BEGIN PRIVATE KEY-----\nbm90LWEtcmVhbC1rZXktYnV0LXN0aWxsLXNlY3JldA==\n-----END PRIVATE KEY-----"

	cases := []struct {
		name   string
		pemKey string
		apiUrl string
	}{
		{"forbidden", testutils.FakeValidPemKey, forbidden.URL},
		{"unreachable", testutils.FakeValidPemKey, unreachable.URL},
		{"invalid key", invalidKey, forbidden.URL},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bearer = ""
			provider, err := NewGhAppTokenProvider(c.pemKey, 12345, 67890, c.apiUrl)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if provider != nil {
				t.Fatal("expected provider to be nil")
			}
			if errors.Unwrap(err) == nil {
				t.Fatalf("expected error to wrap its cause, got %v", err)
			}
			for _, want := range []string{"appId=12345", "installationId=67890", c.apiUrl} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("expected %q in %q", want, err.Error())
				}
			}
			for _, text := range []string{err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err)} {
				assertNoSecret(t, text, c.pemKey, "PRIVATE KEY")
				if bearer != "" {
					assertNoSecret(t, text, bearer)
				}
			}
		})
	}
}

func TestGhAppTokenProvider_FormatDoesNotLeakSecrets(t *testing.T) {
	provider := &ghAppTokenProviderImpl{
		pemKey:         testutils.FakeValidPemKey,
		appID:          12345,
		installationID: 67890,
		token:          "installation-token-value",
		ghApiUrl:       "https://api.example.test",
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x"} {
		text := fmt.Sprintf(verb, provider)
		assertNoSecret(t, text, testutils.FakeValidPemKey, "installation-token-value", "PRIVATE KEY")
		if !strings.Contains(text, "appId=12345") {
			t.Fatalf("expected app id in %q", text)
		}
	}
}

func TestGhAppTokenProvider_GetToken_FailureForbidden(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		if _, err := w.Write([]byte(`{"error":"Forbidden"}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer testServer.Close()

	provider := &ghAppTokenProviderImpl{
		pemKey:         testutils.FakeValidPemKey,
		appID:          12345,
		installationID: 67890,
		ghApiUrl:       testServer.URL,
	}

	_, err := provider.GetToken()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
