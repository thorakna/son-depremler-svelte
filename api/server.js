import express from 'express';
import cors from 'cors';
import fetch from 'node-fetch';
import * as cheerio from 'cheerio';
import iconv from 'iconv-lite';

const app = express();
const PORT = process.env.PORT || 3001;

// Middleware
app.use(cors());
app.use(express.json());

// Cache için
let cachedData = null;
let lastFetch = null;
const CACHE_DURATION = 5 * 60 * 1000; // 5 dakika cache

// Kandilli Rasathanesi URL'si
const KANDILLI_URL = 'http://www.koeri.boun.edu.tr/scripts/lst1.asp';

// Deprem verilerini parse eden fonksiyon
function parseEarthquakeData(htmlContent) {
  try {
    const $ = cheerio.load(htmlContent);
    const earthquakes = [];
    
    // Kandilli sitesindeki tablo yapısını analiz edelim
    // Genellikle <pre> tag'i içinde düz metin formatında veri var
    const preContent = $('pre').text();
    
    if (!preContent) {
      throw new Error('Veri formatı bulunamadı');
    }

    const lines = preContent.split('\n');
    
    // Header satırlarını atlayıp veri satırlarını işle
    let dataStarted = false;
    
    for (let line of lines) {
      line = line.trim();
      
      // Boş satırları atla
      if (!line) continue;
      
      // Header'ları atla (genellikle "Tarih" veya "Date" içeren satırlar)
      if (line.includes('Tarih') || line.includes('Date') || line.includes('----')) {
        dataStarted = true;
        continue;
      }
      
      if (!dataStarted) continue;
      
      // Veri satırını parse et
      const earthquake = parseEarthquakeLine(line);
      if (earthquake) {
        earthquakes.push(earthquake);
      }
    }
    
    return earthquakes.slice(0, 50); // Son 50 depremi döndür
  } catch (error) {
    console.error('Parse hatası:', error);
    throw new Error('Veri parse edilemedi: ' + error.message);
  }
}

// Tek bir deprem satırını parse eden fonksiyon
function parseEarthquakeLine(line) {
  try {
    // Kandilli formatı genellikle şöyle:
    // 2025.01.24 18:30:15 38.3552 38.3095 12.5 -.- 4.2 MALATYA MERKEZ
    
    // Regex ile parse et (flexible)
    const parts = line.split(/\s+/);
    
    if (parts.length < 7) return null;
    
    const date = parts[0];
    const time = parts[1];
    const latitude = parseFloat(parts[2]);
    const longitude = parseFloat(parts[3]);
    const depth = parseFloat(parts[4]);
    // parts[5] genellikle ML (local magnitude)
    const magnitude = parseFloat(parts[6]);
    let location = parts.slice(7).join(' ');
    
    // Location'dan gereksiz karakterleri temizle
    location = location.replace(/^-\.-\s*/, '').trim(); // Başındaki -.- karakterlerini kaldır
    location = location.replace(/\s+/g, ' '); // Fazla boşlukları tek boşluğa çevir
    
    // Geçerli veriler kontrol et
    if (isNaN(latitude) || isNaN(longitude) || isNaN(magnitude)) {
      return null;
    }
    
    // Türkiye saati (UTC+3) olarak datetime oluştur
    const [year, month, day] = date.split('.');
    // Kandilli verisi zaten Türkiye saati, UTC'ye çevirmeden kullan
    const datetime = new Date(`${year}-${month}-${day}T${time}+03:00`);
    
    return {
      magnitude: magnitude.toFixed(1),
      location: location.trim(),
      time: datetime.toISOString(),
      depth: isNaN(depth) ? '0.0' : depth.toFixed(1),
      latitude: latitude.toFixed(4),
      longitude: longitude.toFixed(4),
      region: getRegionFromLocation(location),
      source: 'Kandilli Rasathanesi'
    };
  } catch (error) {
    console.error('Satır parse hatası:', line, error);
    return null;
  }
}

// Lokasyondan bölge çıkarımı yapan fonksiyon
function getRegionFromLocation(location) {
  const regionMap = {
    'ISTANBUL': 'Marmara',
    'IZMIR': 'Ege',
    'ANKARA': 'İç Anadolu',
    'ANTALYA': 'Akdeniz',
    'ADANA': 'Akdeniz',
    'BURSA': 'Marmara',
    'GAZIANTEP': 'Güneydoğu Anadolu',
    'KONYA': 'İç Anadolu',
    'TRABZON': 'Karadeniz',
    'KAYSERI': 'İç Anadolu',
    'MALATYA': 'Doğu Anadolu',
    'ERZURUM': 'Doğu Anadolu',
    'VAN': 'Doğu Anadolu',
    'DIYARBAKIR': 'Güneydoğu Anadolu',
    'SAMSUN': 'Karadeniz',
    'DENIZLI': 'Ege',
    'MUGLA': 'Ege',
    'AYDIN': 'Ege',
    'MANISA': 'Ege'
  };
  
  const upperLocation = location.toUpperCase();
  
  for (const [city, region] of Object.entries(regionMap)) {
    if (upperLocation.includes(city)) {
      return region;
    }
  }
  
  // Deniz bölgeleri
  if (upperLocation.includes('AKDENIZ') || upperLocation.includes('MEDITERRANEAN')) {
    return 'Akdeniz';
  }
  if (upperLocation.includes('EGE') || upperLocation.includes('AEGEAN')) {
    return 'Ege Denizi';
  }
  if (upperLocation.includes('KARADENIZ') || upperLocation.includes('BLACK SEA')) {
    return 'Karadeniz';
  }
  
  return 'Diğer';
}

// Ana endpoint - deprem verilerini getir
app.get('/api/earthquakes', async (req, res) => {
  try {
    const now = Date.now();
    
    // Cache kontrolü
    if (cachedData && lastFetch && (now - lastFetch) < CACHE_DURATION) {
      console.log('Cache\'den veri döndürülüyor...');
      return res.json({
        success: true,
        data: cachedData,
        cached: true,
        lastUpdate: new Date(lastFetch).toISOString()
      });
    }
    
    console.log('Kandilli Rasathanesi\'nden veri çekiliyor...');
    
    // Kandilli sitesinden veri çek
    const response = await fetch(KANDILLI_URL, {
      timeout: 10000,
      headers: {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36'
      }
    });
    
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }
    
    const buffer = await response.arrayBuffer();
    
    // Türkçe karakterler için encoding dönüşümü
    let htmlContent;
    try {
      // ISO-8859-9 (Turkish) encoding'i dene
      htmlContent = iconv.decode(Buffer.from(buffer), 'iso-8859-9');
    } catch {
      // UTF-8 dene
      htmlContent = iconv.decode(Buffer.from(buffer), 'utf-8');
    }
    
    // Veriyi parse et
    const earthquakes = parseEarthquakeData(htmlContent);
    
    if (earthquakes.length === 0) {
      throw new Error('Hiç deprem verisi bulunamadı');
    }
    
    // Cache'e kaydet
    cachedData = earthquakes;
    lastFetch = now;
    
    console.log(`${earthquakes.length} deprem verisi başarıyla parse edildi`);
    
    res.json({
      success: true,
      data: earthquakes,
      count: earthquakes.length,
      cached: false,
      lastUpdate: new Date().toISOString(),
      source: 'Kandilli Rasathanesi - KOERI'
    });
    
  } catch (error) {
    console.error('API Hatası:', error.message);
    
    // Cache'de veri varsa onu döndür
    if (cachedData) {
      return res.json({
        success: true,
        data: cachedData,
        cached: true,
        error: 'Yeni veri çekilemedi, cache\'den döndürülüyor',
        lastUpdate: new Date(lastFetch).toISOString()
      });
    }
    
    res.status(500).json({
      success: false,
      error: error.message,
      message: 'Deprem verileri çekilemedi'
    });
  }
});

// Sağlık kontrolü endpoint'i
app.get('/api/health', (req, res) => {
  res.json({
    success: true,
    message: 'API çalışıyor',
    timestamp: new Date().toISOString(),
    uptime: process.uptime()
  });
});

// Ana sayfa
app.get('/', (req, res) => {
  res.json({
    message: 'Kandilli Rasathanesi Deprem API\'si',
    endpoints: {
      '/api/earthquakes': 'Son deprem verilerini getirir',
      '/api/health': 'API sağlık durumunu kontrol eder'
    },
    source: 'http://www.koeri.boun.edu.tr/scripts/lst1.asp'
  });
});

// Error handler
app.use((err, req, res, next) => {
  console.error('Sunucu hatası:', err);
  res.status(500).json({
    success: false,
    error: 'Sunucu hatası',
    message: err.message
  });
});

// 404 handler
app.use('*', (req, res) => {
  res.status(404).json({
    success: false,
    error: 'Endpoint bulunamadı',
    message: `${req.method} ${req.originalUrl} bulunamadı`
  });
});

// Sunucuyu başlat
app.listen(PORT, () => {
  console.log(`🌍 Kandilli API sunucusu http://localhost:${PORT} adresinde çalışıyor`);
  console.log(`📊 Endpoints:`);
  console.log(`   GET /api/earthquakes - Deprem verileri`);
  console.log(`   GET /api/health - Sağlık kontrolü`);
});

export default app;
