package middleware

import (
	"testing"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	limiter := &loginLimiter{max: maxLoginAttempts, attempts: map[string]loginAttempts{}}
	now := time.Now()

	for i := range maxLoginAttempts {
		if !limiter.take("a", now) {
			t.Fatalf("percobaan %d seharusnya boleh", i+1)
		}
	}
	if limiter.take("a", now) {
		t.Fatal("percobaan berlebih seharusnya ditolak")
	}
	if !limiter.take("b", now) {
		t.Fatal("username lain tidak boleh ikut terkunci")
	}
	if !limiter.take("a", now.Add(loginWindow+time.Second)) {
		t.Fatal("kunci seharusnya lepas setelah jendela waktu lewat")
	}

	limiter.reset("b")
	if _, exists := limiter.attempts["b"]; exists {
		t.Fatal("reset seharusnya menghapus hitungan")
	}
}
