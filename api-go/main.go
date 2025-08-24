package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// Earthquake yapısı
type Earthquake struct {
	Magnitude string `json:"magnitude"`
	Location  string `json:"location"`
	Time      string `json:"time"`
	Depth     string `json:"depth"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Region    string `json:"region"`
	Source    string `json:"source"`
}

// API Response yapısı
type APIResponse struct {
	Success    bool         `json:"success"`
	Data       []Earthquake `json:"data,omitempty"`
	Count      int          `json:"count,omitempty"`
	Cached     bool         `json:"cached"`
	LastUpdate string       `json:"lastUpdate"`
	Source     string       `json:"source,omitempty"`
	Error      string       `json:"error,omitempty"`
	Message    string       `json:"message,omitempty"`
}

// HealthResponse yapısı
type HealthResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Uptime    string `json:"uptime"`
}

// RootResponse yapısı
type RootResponse struct {
	Message   string            `json:"message"`
	Endpoints map[string]string `json:"endpoints"`
	Source    string            `json:"source"`
}

// Global değişkenler
var (
	cachedData    []Earthquake
	lastFetch     time.Time
	cacheDuration = 5 * time.Minute
	kandilliURL   = "http://www.koeri.boun.edu.tr/scripts/lst1.asp"
	startTime     = time.Now()
)

// Bölge haritası
var regionMap = map[string]string{
	"ISTANBUL":   "Marmara",
	"IZMIR":      "Ege",
	"ANKARA":     "İç Anadolu",
	"ANTALYA":    "Akdeniz",
	"ADANA":      "Akdeniz",
	"BURSA":      "Marmara",
	"GAZIANTEP":  "Güneydoğu Anadolu",
	"KONYA":      "İç Anadolu",
	"TRABZON":    "Karadeniz",
	"KAYSERI":    "İç Anadolu",
	"MALATYA":    "Doğu Anadolu",
	"ERZURUM":    "Doğu Anadolu",
	"VAN":        "Doğu Anadolu",
	"DIYARBAKIR": "Güneydoğu Anadolu",
	"SAMSUN":     "Karadeniz",
	"DENIZLI":    "Ege",
	"MUGLA":      "Ege",
	"AYDIN":      "Ege",
	"MANISA":     "Ege",
}

func main() {
	// Gin'i production modda çalıştır
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS ayarları
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config))

	// Ana sayfa
	r.GET("/", handleRoot)

	// API endpoints
	api := r.Group("/api")
	{
		api.GET("/earthquakes", handleEarthquakes)
		api.GET("/health", handleHealth)
	}

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, APIResponse{
			Success: false,
			Error:   "Endpoint bulunamadı",
			Message: fmt.Sprintf("%s %s bulunamadı", c.Request.Method, c.Request.URL.Path),
		})
	})

	// Port ayarı
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002" // Node.js versiyonu 3001'de, Go versiyonu 3002'de
	}

	fmt.Printf("🌍 Kandilli API Go sunucusu http://localhost:%s adresinde çalışıyor\n", port)
	fmt.Println("📊 Endpoints:")
	fmt.Println("   GET /api/earthquakes - Deprem verileri")
	fmt.Println("   GET /api/health - Sağlık kontrolü")

	log.Fatal(r.Run(":" + port))
}

// Ana sayfa handler
func handleRoot(c *gin.Context) {
	response := RootResponse{
		Message: "Kandilli Rasathanesi Deprem API'si (Go)",
		Endpoints: map[string]string{
			"/api/earthquakes": "Son deprem verilerini getirir",
			"/api/health":      "API sağlık durumunu kontrol eder",
		},
		Source: kandilliURL,
	}
	c.JSON(200, response)
}

// Sağlık kontrolü handler
func handleHealth(c *gin.Context) {
	uptime := time.Since(startTime)
	response := HealthResponse{
		Success:   true,
		Message:   "API çalışıyor",
		Timestamp: time.Now().Format(time.RFC3339),
		Uptime:    uptime.String(),
	}
	c.JSON(200, response)
}

// Deprem verileri handler
func handleEarthquakes(c *gin.Context) {
	now := time.Now()

	// Cache kontrolü
	if len(cachedData) > 0 && now.Sub(lastFetch) < cacheDuration {
		log.Println("Cache'den veri döndürülüyor...")
		c.JSON(200, APIResponse{
			Success:    true,
			Data:       cachedData,
			Count:      len(cachedData),
			Cached:     true,
			LastUpdate: lastFetch.Format(time.RFC3339),
		})
		return
	}

	log.Println("Kandilli Rasathanesi'nden veri çekiliyor...")

	// Kandilli sitesinden veri çek
	earthquakes, err := fetchEarthquakeData()
	if err != nil {
		log.Printf("API Hatası: %v", err)

		// Cache'de veri varsa onu döndür
		if len(cachedData) > 0 {
			c.JSON(200, APIResponse{
				Success:    true,
				Data:       cachedData,
				Count:      len(cachedData),
				Cached:     true,
				Error:      "Yeni veri çekilemedi, cache'den döndürülüyor",
				LastUpdate: lastFetch.Format(time.RFC3339),
			})
			return
		}

		c.JSON(500, APIResponse{
			Success: false,
			Error:   err.Error(),
			Message: "Deprem verileri çekilemedi",
		})
		return
	}

	if len(earthquakes) == 0 {
		c.JSON(500, APIResponse{
			Success: false,
			Error:   "Hiç deprem verisi bulunamadı",
			Message: "Deprem verileri çekilemedi",
		})
		return
	}

	// Cache'e kaydet
	cachedData = earthquakes
	lastFetch = now

	log.Printf("%d deprem verisi başarıyla parse edildi", len(earthquakes))

	c.JSON(200, APIResponse{
		Success:    true,
		Data:       earthquakes,
		Count:      len(earthquakes),
		Cached:     false,
		LastUpdate: now.Format(time.RFC3339),
		Source:     "Kandilli Rasathanesi - KOERI",
	})
}

// Kandilli sitesinden deprem verilerini çek
func fetchEarthquakeData() ([]Earthquake, error) {
	// HTTP client oluştur
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Request oluştur
	req, err := http.NewRequest("GET", kandilliURL, nil)
	if err != nil {
		return nil, fmt.Errorf("request oluşturma hatası: %v", err)
	}

	// User-Agent header ekle
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	// Request gönder
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request hatası: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	// Response body'yi oku
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("response okuma hatası: %v", err)
	}

	// Türkçe karakterler için encoding dönüşümü
	var htmlContent string
	// ISO-8859-9 (Turkish) encoding'i dene
	decoder := charmap.ISO8859_9.NewDecoder()
	reader := transform.NewReader(strings.NewReader(string(body)), decoder)
	decoded, err := io.ReadAll(reader)
	if err != nil {
		// UTF-8 olarak dene
		htmlContent = string(body)
	} else {
		htmlContent = string(decoded)
	}

	// HTML'i parse et
	return parseEarthquakeData(htmlContent)
}

// HTML içeriğini parse ederek deprem verilerini çıkar
func parseEarthquakeData(htmlContent string) ([]Earthquake, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("HTML parse hatası: %v", err)
	}

	// <pre> tag'i içindeki metni bul
	preContent := doc.Find("pre").First().Text()
	if preContent == "" {
		return nil, fmt.Errorf("veri formatı bulunamadı")
	}

	lines := strings.Split(preContent, "\n")
	var earthquakes []Earthquake
	dataStarted := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Boş satırları atla
		if line == "" {
			continue
		}

		// Header'ları atla
		if strings.Contains(line, "Tarih") || strings.Contains(line, "Date") || strings.Contains(line, "----") {
			dataStarted = true
			continue
		}

		if !dataStarted {
			continue
		}

		// Veri satırını parse et
		earthquake := parseEarthquakeLine(line)
		if earthquake != nil {
			earthquakes = append(earthquakes, *earthquake)
		}
	}

	// Son 50 depremi döndür
	if len(earthquakes) > 50 {
		earthquakes = earthquakes[:50]
	}

	return earthquakes, nil
}

// Tek bir deprem satırını parse et
func parseEarthquakeLine(line string) *Earthquake {
	// Regex ile whitespace'lere göre ayır
	re := regexp.MustCompile(`\s+`)
	parts := re.Split(strings.TrimSpace(line), -1)

	if len(parts) < 7 {
		return nil
	}

	date := parts[0]
	timeStr := parts[1]
	latStr := parts[2]
	lngStr := parts[3]
	depthStr := parts[4]
	// parts[5] genellikle ML (local magnitude)
	magStr := parts[6]
	location := strings.Join(parts[7:], " ")

	// Location'dan gereksiz karakterleri temizle
	location = regexp.MustCompile(`^-\.-\s*`).ReplaceAllString(location, "")
	location = regexp.MustCompile(`\s+`).ReplaceAllString(location, " ")
	location = strings.TrimSpace(location)

	// Sayısal değerleri parse et
	latitude, err1 := strconv.ParseFloat(latStr, 64)
	longitude, err2 := strconv.ParseFloat(lngStr, 64)
	magnitude, err3 := strconv.ParseFloat(magStr, 64)

	if err1 != nil || err2 != nil || err3 != nil {
		return nil
	}

	depth, err := strconv.ParseFloat(depthStr, 64)
	if err != nil {
		depth = 0.0
	}

	// Türkiye saati (UTC+3) olarak datetime oluştur
	dateParts := strings.Split(date, ".")
	if len(dateParts) != 3 {
		return nil
	}

	year, _ := strconv.Atoi(dateParts[0])
	month, _ := strconv.Atoi(dateParts[1])
	day, _ := strconv.Atoi(dateParts[2])

	timeParts := strings.Split(timeStr, ":")
	if len(timeParts) != 3 {
		return nil
	}

	hour, _ := strconv.Atoi(timeParts[0])
	minute, _ := strconv.Atoi(timeParts[1])
	second, _ := strconv.Atoi(timeParts[2])

	// Türkiye timezone'ı (UTC+3)
	loc, _ := time.LoadLocation("Europe/Istanbul")
	datetime := time.Date(year, time.Month(month), day, hour, minute, second, 0, loc)

	return &Earthquake{
		Magnitude: fmt.Sprintf("%.1f", magnitude),
		Location:  location,
		Time:      datetime.Format(time.RFC3339),
		Depth:     fmt.Sprintf("%.1f", depth),
		Latitude:  fmt.Sprintf("%.4f", latitude),
		Longitude: fmt.Sprintf("%.4f", longitude),
		Region:    getRegionFromLocation(location),
		Source:    "Kandilli Rasathanesi",
	}
}

// Lokasyondan bölge çıkarımı yap
func getRegionFromLocation(location string) string {
	upperLocation := strings.ToUpper(location)

	// Şehir haritasında ara
	for city, region := range regionMap {
		if strings.Contains(upperLocation, city) {
			return region
		}
	}

	// Deniz bölgeleri
	if strings.Contains(upperLocation, "AKDENIZ") || strings.Contains(upperLocation, "MEDITERRANEAN") {
		return "Akdeniz"
	}
	if strings.Contains(upperLocation, "EGE") || strings.Contains(upperLocation, "AEGEAN") {
		return "Ege Denizi"
	}
	if strings.Contains(upperLocation, "KARADENIZ") || strings.Contains(upperLocation, "BLACK SEA") {
		return "Karadeniz"
	}

	return "Diğer"
}
