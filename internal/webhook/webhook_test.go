package webhook

import "testing"

func TestMatches(t *testing.T) {
	tests := []struct {
		filter []string
		event  string
		want   bool
	}{
		{nil, "post.created", true},
		{[]string{"*"}, "user.deleted", true},
		{[]string{"post.*"}, "post.updated", true},
		{[]string{"post.*"}, "posts.updated", false},
		{[]string{"post.created"}, "post.created", true},
		{[]string{"post.created"}, "post.deleted", false},
		{[]string{"user.*", "like.created"}, "like.created", true},
	}
	for _, tt := range tests {
		if got := Matches(tt.filter, tt.event); got != tt.want {
			t.Errorf("Matches(%v, %q) = %v; want %v", tt.filter, tt.event, got, tt.want)
		}
	}
}

func TestSignAndVerify(t *testing.T) {
	body := []byte(`{"id":"evt_1"}`)
	// echo -n '1700000000.{"id":"evt_1"}' | openssl dgst -sha256 -hmac secret
	const want = "sha256=af784f27423c462e20039559cd4264140f7b7ed4c9090e26fd663faa5eeb8dda"
	got := Sign("secret", "1700000000", body)
	if got != want {
		t.Errorf("Sign = %q; want %q", got, want)
	}
	if !Verify("secret", "1700000000", body, got) {
		t.Error("Verify rejected its own signature")
	}
	if Verify("other", "1700000000", body, got) || Verify("secret", "1700000001", body, got) {
		t.Error("Verify accepted a wrong secret or timestamp")
	}
}
