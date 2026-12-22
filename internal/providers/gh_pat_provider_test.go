package providers

import (
	"fmt"
	"strings"
	"testing"
)

func TestGhPatProvider_FormatDoesNotLeakToken(t *testing.T) {
	provider := &ghPatProviderImpl{token: "test-token"}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x"} {
		if text := fmt.Sprintf(verb, provider); strings.Contains(text, "test-token") {
			t.Fatalf("token found in %q", text)
		}
	}
}

func TestGhPatProvider_GetToken_Success(t *testing.T) {
	provider := &ghPatProviderImpl{token: "test-token"}
	token, err := provider.GetToken()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token != "test-token" {
		t.Errorf("expected token 'test-token', got %v", token)
	}
}

func TestGhPatProvider_GetToken_Failure(t *testing.T) {
	provider := &ghPatProviderImpl{token: ""}
	_, err := provider.GetToken()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
