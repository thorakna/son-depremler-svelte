# Kandilli Rasathanesi Deprem API'si - Go Versiyonu

Bu proje, Kandilli Rasathanesi'nden gerçek zamanlı deprem verilerini çekip JSON API olarak sunan Go dilinde yazılmış bir web servisidir.

## 🚀 Özellikler

- 🌍 **Gerçek zamanlı veriler** - Kandilli Rasathanesi'nden canlı deprem verileri
- ⚡ **Yüksek performans** - Go'nun native performansı
- 🔄 **Cache sistemi** - 5 dakika cache ile hızlı erişim
- 🌐 **CORS desteği** - Tüm origin'lere açık
- 📊 **JSON API** - RESTful API tasarımı
- 🛡️ **Hata yönetimi** - Graceful error handling
- 🔧 **Encoding desteği** - Türkçe karakter desteği (ISO-8859-9)

## 📦 Kurulum

### Gereksinimler
- Go 1.19 veya üzeri

### Kurulum Adımları

1. **Bağımlılıkları yükle:**
```bash
cd api-go
go mod tidy
```

2. **Sunucuyu başlat:**
```bash
go run main.go
```

3. **Veya build edip çalıştır:**
```bash
go build -o kandilli-api main.go
./kandilli-api
```

## 🌐 API Endpoints

### Base URL
```
http://localhost:3002
```

### Endpoints

#### `GET /`
API dokümantasyonu ve endpoint listesi

**Response:**
```json
{
  "message": "Kandilli Rasathanesi Deprem API'si (Go)",
  "endpoints": {
    "/api/earthquakes": "Son deprem verilerini getirir",
    "/api/health": "API sağlık durumunu kontrol eder"
  },
  "source": "http://www.koeri.boun.edu.tr/scripts/lst1.asp"
}
```

#### `GET /api/earthquakes`
Son 50 deprem verisini getir

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "magnitude": "4.2",
      "location": "MALATYA MERKEZ",
      "time": "2025-01-24T18:30:00+03:00",
      "depth": "12.5",
      "latitude": "38.3552",
      "longitude": "38.3095",
      "region": "Doğu Anadolu",
      "source": "Kandilli Rasathanesi"
    }
  ],
  "count": 50,
  "cached": false,
  "lastUpdate": "2025-01-24T21:30:00Z",
  "source": "Kandilli Rasathanesi - KOERI"
}
```

#### `GET /api/health`
API sağlık durumu

**Response:**
```json
{
  "success": true,
  "message": "API çalışıyor",
  "timestamp": "2025-01-24T21:30:00Z",
  "uptime": "2h15m30s"
}
```

## ⚙️ Yapılandırma

### Environment Variables

- `PORT` - Server portu (varsayılan: 3002)
- `GIN_MODE` - Gin modu (varsayılan: release)

### Örnek:
```bash
PORT=8080 GIN_MODE=debug go run main.go
```

## 🏗️ Proje Yapısı

```
api-go/
├── main.go          # Ana uygulama dosyası
├── go.mod           # Go modül dosyası
├── go.sum           # Bağımlılık hash'leri
└── README.md        # Bu dosya
```

## 📊 Veri Formatı

### Earthquake Struct
```go
type Earthquake struct {
    Magnitude string `json:"magnitude"`  // Deprem büyüklüğü
    Location  string `json:"location"`   // Deprem lokasyonu
    Time      string `json:"time"`       // Deprem zamanı (RFC3339)
    Depth     string `json:"depth"`      // Derinlik (km)
    Latitude  string `json:"latitude"`   // Enlem
    Longitude string `json:"longitude"`  // Boylam
    Region    string `json:"region"`     // Bölge
    Source    string `json:"source"`     // Veri kaynağı
}
```

## 🔄 Cache Sistemi

- **Cache süresi**: 5 dakika
- **Fallback**: Cache varsa hata durumunda cache'den veri döner
- **Auto-refresh**: Cache süresi dolunca otomatik yenilenir

## 🌍 Bölge Haritası

API, lokasyon bilgisine göre otomatik bölge ataması yapar:

- **Marmara**: İstanbul, Bursa
- **Ege**: İzmir, Denizli, Muğla, Aydın, Manisa
- **İç Anadolu**: Ankara, Konya, Kayseri
- **Akdeniz**: Antalya, Adana
- **Karadeniz**: Trabzon, Samsun
- **Doğu Anadolu**: Malatya, Erzurum, Van
- **Güneydoğu Anadolu**: Gaziantep, Diyarbakır

## 🛠️ Geliştirme

### Debug Mode
```bash
GIN_MODE=debug go run main.go
```

### Test
```bash
# API'yi test et
curl http://localhost:3002/api/earthquakes

# Sağlık kontrolü
curl http://localhost:3002/api/health
```

### Build
```bash
# Linux için
GOOS=linux GOARCH=amd64 go build -o kandilli-api-linux main.go

# Windows için
GOOS=windows GOARCH=amd64 go build -o kandilli-api.exe main.go

# macOS için
GOOS=darwin GOARCH=amd64 go build -o kandilli-api-macos main.go
```

## 📝 Bağımlılıklar

- `github.com/gin-gonic/gin` - Web framework
- `github.com/gin-contrib/cors` - CORS middleware
- `github.com/PuerkitoBio/goquery` - HTML parsing
- `golang.org/x/text` - Text encoding

## 🚦 Durum Kodları

- `200` - Başarılı
- `404` - Endpoint bulunamadı
- `500` - Sunucu hatası

## 💡 Notlar

- Node.js versiyonu port 3001'de çalışırken, Go versiyonu port 3002'de çalışır
- Türkçe karakter desteği için ISO-8859-9 encoding kullanılır
- Cache sistemi memory'de tutulur (production'da Redis kullanılabilir)
- CORS tüm origin'lere açık (production'da kısıtlanmalı)

## 📄 Lisans

MIT
