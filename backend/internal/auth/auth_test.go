package auth

import "testing"

func TestValidEmail(t *testing.T) {
	cases := []struct {
		email string
		want  bool
	}{
		{"user@example.com", true},
		{"a@b.co", true},
		{"UPPER@Example.COM", true},
		{"no-at-sign", false},
		{"@nolocal.com", false},
		{"nodomains@", false},
		{"user@nodot", false},
		{"user@.com", false},
		{"user@domain.", false},
		{"", false},
	}
	for _, c := range cases {
		if got := validEmail(c.email); got != c.want {
			t.Errorf("validEmail(%q) = %v, want %v", c.email, got, c.want)
		}
	}
}

func TestIssueAndVerifyToken(t *testing.T) {
	// Issue then verify with the same service.
	svc := &Service{cfg: testConfig("super-secret-test-secret")}
	token, err := svc.IssueToken("user-123", "rider")
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	claims, err := svc.VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken: %v", err)
	}
	if claims.UserID != "user-123" {
		t.Errorf("UserID = %q, want user-123", claims.UserID)
	}
	if claims.Role != "rider" {
		t.Errorf("Role = %q, want rider", claims.Role)
	}
}

func TestVerifyTokenWrongSecret(t *testing.T) {
	issuer := &Service{cfg: testConfig("secret-A")}
	token, _ := issuer.IssueToken("u", "driver")

	verifier := &Service{cfg: testConfig("secret-B")}
	if _, err := verifier.VerifyToken(token); err == nil {
		t.Error("expected error when verifying with a different secret")
	}
}

func TestVerifyTokenGarbage(t *testing.T) {
	svc := &Service{cfg: testConfig("x")}
	for _, bad := range []string{"", "not.a.jwt", "a.b.c", "eyJ.blah"} {
		if _, err := svc.VerifyToken(bad); err == nil {
			t.Errorf("expected error for token %q", bad)
		}
	}
}

func TestVerifyTokenWrongAlgorithm(t *testing.T) {
	// A token signed with alg=none must be rejected.
	svc := &Service{cfg: testConfig("x")}
	// "eyJhbGciOiJub25lIn0." is {"alg":"none"} header + empty payload
	bad := "eyJhbGciOiJub25lIn0.eyJ1aWQiOiJ1Iiwicm9sZSI6InJpZGVyIn0."
	if _, err := svc.VerifyToken(bad); err == nil {
		t.Error("alg=none token must be rejected")
	}
}
