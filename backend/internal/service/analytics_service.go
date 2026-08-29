package service

import (
	"context"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"url-shortener/internal/models"
	"url-shortener/internal/repository"
)

const (
	queueCapacity = 1024
	queueWorkers  = 4
	writeTimeout  = 5 * time.Second
)

// AnalyticsService собирает данные о переходах.
//
// Запись клика вынесена в фоновую очередь: раньше редирект синхронно ждал
// INSERT в clicks плюс UPDATE в links, добавляя два похода в БД к каждому
// переходу. Ошибки записи при этом молча проглатывались через `_ =`.
type AnalyticsService struct {
	clicks *repository.ClickRepository
	queue  chan *models.Click
	wg     sync.WaitGroup

	closeOnce sync.Once
	closed    chan struct{}

	// dropped считает клики, потерянные из-за переполнения очереди.
	mu      sync.Mutex
	dropped int64
}

func NewAnalyticsService(clicks *repository.ClickRepository) *AnalyticsService {
	s := &AnalyticsService{
		clicks: clicks,
		queue:  make(chan *models.Click, queueCapacity),
		closed: make(chan struct{}),
	}

	for i := 0; i < queueWorkers; i++ {
		s.wg.Add(1)
		go s.worker()
	}

	return s
}

func (s *AnalyticsService) worker() {
	defer s.wg.Done()

	for click := range s.queue {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		if err := s.clicks.Record(ctx, click); err != nil {
			log.Printf("[analytics] не удалось записать клик по ссылке %d: %v", click.LinkID, err)
		}
		cancel()
	}
}

// Enqueue ставит клик в очередь и никогда не блокирует редирект.
// Если очередь переполнена, клик теряется — но пользователь всё равно
// уходит по ссылке. Для аналитики это приемлемый компромисс.
func (s *AnalyticsService) Enqueue(click *models.Click) {
	select {
	case <-s.closed:
		return
	default:
	}

	select {
	case s.queue <- click:
	default:
		s.mu.Lock()
		s.dropped++
		count := s.dropped
		s.mu.Unlock()

		if count%100 == 1 {
			log.Printf("[analytics] очередь переполнена, потеряно кликов: %d", count)
		}
	}
}

// Shutdown дожидается, пока воркеры допишут накопленные клики.
func (s *AnalyticsService) Shutdown(ctx context.Context) error {
	s.closeOnce.Do(func() {
		close(s.closed)
		close(s.queue)
	})

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stats отдаёт агрегаты по ссылке.
func (s *AnalyticsService) Stats(ctx context.Context, linkID int64) (*models.ClickStats, error) {
	return s.clicks.Stats(ctx, linkID)
}

// ClickFromRequest вытаскивает всё нужное из запроса синхронно.
// Держать *http.Request в горутине нельзя: после возврата хендлера
// сервер переиспользует объект запроса.
func ClickFromRequest(r *http.Request, linkID int64) *models.Click {
	ua := truncate(r.UserAgent(), 512)

	return &models.Click{
		LinkID:          linkID,
		UserAgent:       ua,
		Referrer:        truncate(r.Referer(), 512),
		IPAddress:       ClientIP(r),
		DeviceType:      ParseDeviceType(ua),
		Browser:         ParseBrowser(ua),
		OperatingSystem: ParseOS(ua),
		// Country и City заполняются только при подключённом GeoIP-провайдере.
	}
}

// ClientIP определяет адрес клиента с учётом прокси.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			return truncate(strings.TrimSpace(first), 45)
		}
		return truncate(strings.TrimSpace(forwarded), 45)
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return truncate(realIP, 45)
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return truncate(r.RemoteAddr, 45)
	}
	return truncate(host, 45)
}

// ParseDeviceType различает планшет, телефон и десктоп.
// Планшеты проверяются первыми: у iPad в user-agent есть и "mobile",
// из-за чего старый порядок условий записывал их как Mobile.
func ParseDeviceType(userAgent string) string {
	ua := strings.ToLower(userAgent)

	switch {
	case strings.Contains(ua, "ipad"), strings.Contains(ua, "tablet"),
		strings.Contains(ua, "android") && !strings.Contains(ua, "mobile"):
		return "Tablet"
	case strings.Contains(ua, "mobile"), strings.Contains(ua, "android"),
		strings.Contains(ua, "iphone"), strings.Contains(ua, "ipod"):
		return "Mobile"
	case ua == "":
		return "Unknown"
	default:
		return "Desktop"
	}
}

// ParseBrowser определяет браузер. Порядок важен: Edge и Opera
// представляются как Chrome, а Chrome — как Safari.
func ParseBrowser(userAgent string) string {
	ua := strings.ToLower(userAgent)

	switch {
	case strings.Contains(ua, "edg/"), strings.Contains(ua, "edga/"), strings.Contains(ua, "edgios/"):
		return "Edge"
	case strings.Contains(ua, "opr/"), strings.Contains(ua, "opera"):
		return "Opera"
	case strings.Contains(ua, "yabrowser"):
		return "Yandex Browser"
	case strings.Contains(ua, "firefox"), strings.Contains(ua, "fxios"):
		return "Firefox"
	case strings.Contains(ua, "chrome"), strings.Contains(ua, "crios"):
		return "Chrome"
	case strings.Contains(ua, "safari"):
		return "Safari"
	case strings.Contains(ua, "trident"), strings.Contains(ua, "msie"):
		return "Internet Explorer"
	case strings.Contains(ua, "curl"), strings.Contains(ua, "wget"), strings.Contains(ua, "bot"):
		return "Bot / CLI"
	default:
		return "Unknown"
	}
}

// ParseOS определяет операционную систему.
func ParseOS(userAgent string) string {
	ua := strings.ToLower(userAgent)

	switch {
	case strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"), strings.Contains(ua, "ipod"):
		return "iOS"
	case strings.Contains(ua, "android"):
		return "Android"
	case strings.Contains(ua, "windows"):
		return "Windows"
	case strings.Contains(ua, "mac os"), strings.Contains(ua, "macintosh"), strings.Contains(ua, "darwin"):
		return "macOS"
	case strings.Contains(ua, "linux"), strings.Contains(ua, "x11"):
		return "Linux"
	default:
		return "Unknown"
	}
}

// truncate обрезает строку до лимита колонки, чтобы длинный user-agent
// не ронял INSERT ошибкой "value too long".
func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit]
}
