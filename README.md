# Son Depremler - Kandilli Rasathanesi Web Uygulaması

Bu proje, **Kandilli Rasathanesi (KOERI)** verilerinden gerçek zamanlı deprem bilgilerini çekip modern bir arayüzde gösteren Svelte web uygulamasıdır.

## 🌍 Veri Kaynağı

- **Kandilli Rasathanesi - KOERI**: http://www.koeri.boun.edu.tr/scripts/lst1.asp
- Gerçek zamanlı deprem verileri
- 5 dakika cache sistemi ile performans optimizasyonu

## 🚀 Hızlı Başlatma

### Otomatik Başlatma Script'leri:

#### Windows için:
```cmd
# Node.js API ile başlat
start.bat

# Go API ile başlat
start-go.bat
```

#### Linux/Mac için:
```bash
# Executable yap (sadece ilk kez)
chmod +x start.sh start-go.sh

# Node.js API ile başlat
./start.sh

# Go API ile başlat
./start-go.sh
```

### Manuel başlatma:

#### Node.js API ile:
```bash
# 1. API sunucusunu başlat (Terminal 1)
cd api
npm install
npm start

# 2. Frontend'i başlat (Terminal 2)
npm install
npm run dev
```

#### Go API ile:
```bash
# 1. Go API sunucusunu başlat (Terminal 1)
cd api-go
go mod tidy
go run main.go

# 2. Frontend'i başlat (Terminal 2)
npm install
npm run dev
```

**Not**: Frontend her iki API ile de uyumludur. Go API port 3002'de, Node.js API port 3001'de çalışır.

## 🏗️ Proje Yapısı

```
├── src/                    # Svelte frontend
│   ├── components/        # UI bileşenleri
│   ├── App.svelte        # Ana uygulama
│   └── main.js           # Giriş noktası
├── api/                   # Node.js API server
│   ├── server.js         # API server kodu
│   └── package.json      # API bağımlılıkları
├── api-go/               # Go API server (alternatif)
│   ├── main.go          # Go API server kodu
│   ├── go.mod           # Go modül dosyası
│   └── README.md        # Go API dokümantasyonu
├── start.bat             # Windows başlatıcı
├── start.ps1             # PowerShell başlatıcı
└── README.md
```

## � Özellikler

- 📱 **Responsive tasarım** - Tüm cihazlarda mükemmel görünüm
- 🌍 **Gerçek zamanlı veriler** - Kandilli Rasathanesi'nden canlı deprem verileri
- 📊 **İstatistiksel gösterimler** - Toplam deprem sayısı ve en büyük büyüklük
- 🎨 **Modern arayüz** - Büyüklüğe göre renk kodlaması ve animasyonlar
- ⚡ **Hızlı performans** - 5 dakika cache sistemi
- 🔄 **Otomatik güncelleme** - Manuel yenileme ve zaman gösterimi
- 🌐 **RESTful API** - Bağımsız API servisi

## 🛠️ Teknolojiler

### Frontend
- **Svelte 4** - Reactive frontend framework
- **Vite** - Build tool ve development server
- **CSS3** - Modern styling ve animasyonlar

### Backend API
- **Node.js** - JavaScript runtime
- **Express.js** - Web framework
- **Cheerio** - HTML parsing
- **node-fetch** - HTTP client
- **iconv-lite** - Encoding dönüşümü

### Alternative Go API
- **Go 1.19+** - High performance backend
- **Gin** - Web framework
- **GoQuery** - HTML parsing
- **golang.org/x/text** - Text encoding

## 📊 API Endpoints

### Node.js API (Port 3001)
```
GET /api/earthquakes    # Deprem verilerini getir
GET /api/health        # API sağlık durumu
GET /                  # API dokümantasyonu
```

### Go API (Port 3002)
```
GET /api/earthquakes    # Deprem verilerini getir
GET /api/health        # API sağlık durumu
GET /                  # API dokümantasyonu
```

### API Response Format:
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
  "lastUpdate": "2025-01-24T21:30:00Z"
}
```

## 📝 Komutlar

### Frontend (Svelte)
```bash
npm run dev      # Development sunucusu (Port 3000)
npm run build    # Production build
npm run preview  # Production build önizleme
```

### Backend API
```bash
cd api
npm start        # Production server (Port 3001)
npm run dev      # Development server (auto-restart)
```

## 🔧 Yapılandırma

### API Ayarları
`api/server.js` dosyasında:
- `PORT`: Server portu (varsayılan: 3001)
- `CACHE_DURATION`: Cache süresi (varsayılan: 5 dakika)

### CORS Ayarları
API tüm origin'lere açık. Production'da kısıtlama ekleyin:
```javascript
app.use(cors({
  origin: ['http://localhost:3000', 'https://yourdomain.com']
}));
```

## 🎨 Özelleştirme

### Renk Paleti

Uygulama, deprem büyüklüklerine göre renk kodlaması kullanır:

- 🔴 **Kırmızı** (5.0+) - Büyük depremler
- 🟠 **Turuncu** (4.0-4.9) - Orta büyüklük depremler  
- 🟡 **Sarı** (3.0-3.9) - Küçük depremler
- 🟢 **Yeşil** (3.0 altı) - Çok küçük depremler

### Stil Özelleştirme

Ana stil dosyaları:
- `src/app.css` - Global stiller
- `src/App.svelte` - Ana uygulama stilleri
- `src/components/*.svelte` - Bileşen stilleri

## 📱 Responsive Tasarım

Uygulama tüm cihaz boyutlarına uyumlu olarak tasarlanmıştır:
- 📱 Mobil (< 768px)
- 📱 Tablet (768px - 1024px)
- 🖥️ Desktop (> 1024px)

## 🔄 Veri Yenileme

- Manuel yenileme butonu
- Otomatik güncelleme zamanı gösterimi
- Hata durumunda tekrar deneme seçeneği

## 🚧 Geliştirme Notları

- TypeScript desteği eklenebilir
- PWA özellikleri eklenebilir
- Harita entegrasyonu yapılabilir
- Push notification desteği eklenebilir

## 📄 Lisans

Bu proje MIT lisansı altında lisanslanmıştır.

## 🤝 Katkıda Bulunma

1. Fork edin
2. Feature branch oluşturun (`git checkout -b feature/amazing-feature`)
3. Commit yapın (`git commit -m 'Add some amazing feature'`)
4. Branch'e push yapın (`git push origin feature/amazing-feature`)
5. Pull Request oluşturun

## 📞 İletişim

Herhangi bir sorunuz veya öneriniz için issue açabilirsiniz.
