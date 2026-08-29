package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	uaChrome  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
	uaEdge    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36 Edg/120.0"
	uaSafari  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
	uaIPhone  = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	uaIPad    = "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	uaAndroid = "Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Mobile Safari/537.36"
	uaOpera   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36 OPR/106.0"
	uaFirefox = "Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0"
)

func TestParseBrowser(t *testing.T) {
	tests := []struct{ name, ua, want string }{
		{"chrome", uaChrome, "Chrome"},
		// Edge и Opera представляются как Chrome — их надо проверять раньше.
		{"edge не считается chrome", uaEdge, "Edge"},
		{"opera не считается chrome", uaOpera, "Opera"},
		// Chrome содержит "Safari" в user-agent.
		{"safari", uaSafari, "Safari"},
		{"firefox", uaFirefox, "Firefox"},
		{"пустой", "", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseBrowser(tt.ua); got != tt.want {
				t.Fatalf("ParseBrowser = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestParseDeviceType(t *testing.T) {
	tests := []struct{ name, ua, want string }{
		{"десктоп", uaChrome, "Desktop"},
		{"iphone", uaIPhone, "Mobile"},
		{"android телефон", uaAndroid, "Mobile"},
		// У iPad в user-agent есть "Mobile", поэтому старый порядок
		// условий записывал планшеты как телефоны.
		{"ipad это планшет", uaIPad, "Tablet"},
		{"пустой", "", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseDeviceType(tt.ua); got != tt.want {
				t.Fatalf("ParseDeviceType = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestParseOS(t *testing.T) {
	tests := []struct{ name, ua, want string }{
		{"windows", uaChrome, "Windows"},
		{"macos", uaSafari, "macOS"},
		{"ios", uaIPhone, "iOS"},
		{"android", uaAndroid, "Android"},
		{"linux", uaFirefox, "Linux"},
		{"пустой", "", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseOS(tt.ua); got != tt.want {
				t.Fatalf("ParseOS = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		want       string
	}{
		{"из RemoteAddr", "192.0.2.10:54321", nil, "192.0.2.10"},
		{"первый из X-Forwarded-For", "10.0.0.1:1234",
			map[string]string{"X-Forwarded-For": "203.0.113.5, 70.41.3.18"}, "203.0.113.5"},
		{"одиночный X-Forwarded-For", "10.0.0.1:1234",
			map[string]string{"X-Forwarded-For": "203.0.113.5"}, "203.0.113.5"},
		{"X-Real-IP", "10.0.0.1:1234",
			map[string]string{"X-Real-IP": "198.51.100.7"}, "198.51.100.7"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/abc", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}

			if got := ClientIP(req); got != tt.want {
				t.Fatalf("ClientIP = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

// Длинный user-agent не должен ронять INSERT ошибкой value too long.
func TestClickFromRequestTruncatesLongFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/abc", nil)
	req.RemoteAddr = "192.0.2.10:1111"
	req.Header.Set("User-Agent", strings.Repeat("x", 5000))
	req.Header.Set("Referer", "https://example.com/"+strings.Repeat("y", 5000))

	click := ClickFromRequest(req, 42)

	if click.LinkID != 42 {
		t.Fatalf("LinkID = %d, ожидалось 42", click.LinkID)
	}
	if len(click.UserAgent) > 512 {
		t.Fatalf("UserAgent не обрезан: %d символов", len(click.UserAgent))
	}
	if len(click.Referrer) > 512 {
		t.Fatalf("Referrer не обрезан: %d символов", len(click.Referrer))
	}
}
