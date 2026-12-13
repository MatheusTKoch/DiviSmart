package auth

import (
	"testing"
	"time"
)

func TestCreateMatchesNodeHMAC(t *testing.T) {
	carteira := 7
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	token, err := Create("test-session-secret", 42, false, true, &carteira, now, MaxAge)
	if err != nil {
		t.Fatal(err)
	}
	const golden = "eyJ1c2VySWQiOjQyLCJpc0RlbW8iOmZhbHNlLCJjYW5Mb2dvdXQiOnRydWUsImNhcnRlaXJhSWQiOjcsImV4cCI6MTcxNzI3OTIwMDAwMH0.zpcKLbQCQ7dSDmh0kAV7WGdC-qC3FtiqCdCcItIueQA"
	if token != golden {
		t.Fatalf("token mismatch\n got %s\nwant %s", token, golden)
	}
	claims, ok := Verify("test-session-secret", token, now)
	if !ok {
		t.Fatal("expected valid token")
	}
	if claims.UserID != 42 || claims.IsDemo || !claims.CanLogout || claims.CarteiraID == nil || *claims.CarteiraID != 7 {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestCreateNullCarteira(t *testing.T) {
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	token, err := Create("test-session-secret", 1, false, true, nil, now, MaxAge)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "eyJ1c2VySWQiOjEsImlzRGVtbyI6ZmFsc2UsImNhbkxvZ291dCI6dHJ1ZSwiY2FydGVpcmFJZCI6bnVsbCwiZXhwIjoxNzE3Mjc5MjAwMDAwfQ."
	if len(token) <= len(prefix) || token[:len(prefix)] != prefix {
		t.Fatalf("payload prefix mismatch: %s", token)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	token, err := Create("test-session-secret", 1, false, true, nil, now, MaxAge)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Verify("test-session-secret", "sem-ponto", now); ok {
		t.Fatal("malformed token accepted")
	}
	payload, _, _ := splitOnce(token)
	if _, ok := Verify("test-session-secret", payload+".assinatura-invalida", now); ok {
		t.Fatal("bad signature accepted")
	}
	if _, ok := Verify("other-secret", token, now); ok {
		t.Fatal("wrong secret accepted")
	}
	if _, ok := Verify("test-session-secret", token, now.Add(MaxAge)); ok {
		t.Fatal("expired token accepted")
	}
	if _, ok := ReadBearer("test-session-secret", token, now); ok {
		t.Fatal("missing Bearer prefix accepted")
	}
	if _, ok := ReadBearer("test-session-secret", "Bearer "+token, now); !ok {
		t.Fatal("Bearer token rejected")
	}
}

func splitOnce(token string) (string, string, bool) {
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			return token[:i], token[i+1:], true
		}
	}
	return "", "", false
}
