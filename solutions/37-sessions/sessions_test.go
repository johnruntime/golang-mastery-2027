package sessions

import (
	"net/http"
	"testing"
)

func TestSessionCookie(t *testing.T) {
	c := SessionCookie("abc")
	if c.Name != "__Host-session" || c.Value != "abc" || c.Path != "/" || c.Domain != "" {
		t.Errorf("cookie = %+v", c)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("unsafe attributes: %+v", c)
	}
}
