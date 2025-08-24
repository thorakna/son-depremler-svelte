<script>
  import { onMount, onDestroy } from 'svelte';
  
  export let earthquakes = [];
  export let getMagnitudeColor;
  
  let mapContainer;
  let map;
  let markersGroup;
  
  // Harita başlatma
  onMount(async () => {
    try {
      // Leaflet'i dinamik olarak yükle
      const L = await import('leaflet');
      
      // CSS'leri yükle
      const leafletCSS = document.createElement('link');
      leafletCSS.rel = 'stylesheet';
      leafletCSS.href = 'https://unpkg.com/leaflet@1.9.4/dist/leaflet.css';
      document.head.appendChild(leafletCSS);
      
      // Marker Cluster CSS'i yükle
      const clusterCSS = document.createElement('link');
      clusterCSS.rel = 'stylesheet';
      clusterCSS.href = 'https://unpkg.com/leaflet.markercluster@1.4.1/dist/MarkerCluster.css';
      document.head.appendChild(clusterCSS);
      
      const clusterDefaultCSS = document.createElement('link');
      clusterDefaultCSS.rel = 'stylesheet';
      clusterDefaultCSS.href = 'https://unpkg.com/leaflet.markercluster@1.4.1/dist/MarkerCluster.Default.css';
      document.head.appendChild(clusterDefaultCSS);
      
      // Önce Leaflet'i global olarak ayarla
      window.L = L.default;
      
      // Marker Cluster JS'i yükle ve bekle
      await new Promise((resolve, reject) => {
        const clusterScript = document.createElement('script');
        clusterScript.src = 'https://unpkg.com/leaflet.markercluster@1.4.1/dist/leaflet.markercluster.js';
        clusterScript.onload = resolve;
        clusterScript.onerror = reject;
        document.head.appendChild(clusterScript);
      });
      
      // Haritayı başlat
      initMap();
      
    } catch (error) {
      console.error('Harita yükleme hatası:', error);
      // Fallback: clustering olmadan haritayı başlat
      const L = await import('leaflet');
      window.L = L.default;
      initMapWithoutClustering();
    }
  });
  
  // Cluster ile harita başlatma fonksiyonu
  function initMap() {
    const L = window.L;
    
    // Haritayı başlat - Türkiye merkezi
    map = L.map(mapContainer, {
      center: [39.0, 35.0], // Türkiye merkezi
      zoom: 6,
      zoomControl: true,
      scrollWheelZoom: true
    });
    
    // Tile layer ekle
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '© OpenStreetMap contributors',
      maxZoom: 18
    }).addTo(map);
    
    // Marker cluster kontrol et
    if (L.markerClusterGroup) {
      // Marker cluster grubu oluştur
      markersGroup = L.markerClusterGroup({
        // Cluster özelleştirmeleri
        maxClusterRadius: 50, // Cluster yarıçapı
        disableClusteringAtZoom: 10, // Bu zoom'dan sonra clustering iptal
        spiderfyOnMaxZoom: true, // Max zoom'da spider görünümü
        showCoverageOnHover: true, // Hover'da coverage gösterme
        zoomToBoundsOnClick: true, // Cluster'a tıklayınca zoom yap
        iconCreateFunction: function(cluster) {
          const count = cluster.getChildCount();
          const markers = cluster.getAllChildMarkers();
          
          // Cluster içindeki en büyük magnitude'u bul
          let maxMagnitude = 0;
          markers.forEach(marker => {
            const mag = parseFloat(marker.options.magnitude || 0);
            if (mag > maxMagnitude) maxMagnitude = mag;
          });
          
          // Cluster boyutu
          let size = 'small';
          if (count >= 100) size = 'large';
          else if (count >= 10) size = 'medium';
          
          // Cluster rengi (en büyük magnitude'a göre)
          const color = getMagnitudeColor(maxMagnitude);
          
          const clusterSize = size === 'large' ? 50 : size === 'medium' ? 40 : 30;
          
          return L.divIcon({
            html: `
              <div style="
                width: ${clusterSize}px;
                height: ${clusterSize}px;
                background: ${color};
                background: radial-gradient(circle, ${color} 0%, ${color}aa 100%);
                color: white;
                border: 3px solid white;
                border-radius: 50%;
                text-align: center;
                font-weight: bold;
                font-size: ${size === 'large' ? '14px' : size === 'medium' ? '12px' : '10px'};
                box-shadow: 0 4px 12px rgba(0,0,0,0.3);
                display: flex;
                align-items: center;
                justify-content: center;
                line-height: 1;
              ">
                ${count}
              </div>
            `,
            className: `marker-cluster marker-cluster-${size}`,
            iconSize: L.point(clusterSize, clusterSize)
          });
        }
      }).addTo(map);
      
      console.log('Marker clustering etkinleştirildi');
    } else {
      console.warn('Marker clustering mevcut değil, normal layer group kullanılıyor');
      markersGroup = L.layerGroup().addTo(map);
    }
    
    // İlk veriyi yükle
    updateMarkers();
  }
  
  // Clustering olmadan harita başlatma (fallback)
  function initMapWithoutClustering() {
    const L = window.L;
    
    // Haritayı başlat
    map = L.map(mapContainer, {
      center: [39.0, 35.0],
      zoom: 6,
      zoomControl: true,
      scrollWheelZoom: true
    });
    
    // Tile layer ekle
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '© OpenStreetMap contributors',
      maxZoom: 18
    }).addTo(map);
    
    // Normal layer group
    markersGroup = L.layerGroup().addTo(map);
    
    console.log('Harita clustering olmadan başlatıldı');
    
    // İlk veriyi yükle
    updateMarkers();
  }
  
  // Harita temizleme
  onDestroy(() => {
    if (map) {
      map.remove();
    }
  });
  
  // Deprem verisi değiştiğinde marker'ları güncelle
  $: if (map && earthquakes) {
    updateMarkers();
  }
  
  // Marker'ları güncelleme fonksiyonu
  function updateMarkers() {
    if (!map || !markersGroup) return;
    
    const L = window.L; // Global L kullan
    if (!L) {
      console.error('Leaflet yüklenemedi');
      return;
    }
    
    // Önceki marker'ları temizle
    markersGroup.clearLayers();
    
    earthquakes.forEach((earthquake, index) => {
      const lat = parseFloat(earthquake.latitude);
      const lng = parseFloat(earthquake.longitude);
      const magnitude = parseFloat(earthquake.magnitude);
      
      if (isNaN(lat) || isNaN(lng)) return;
      
      // Büyüklüğe göre marker boyutu - daha büyük yaptık
      const baseSize = magnitude * 6; // 4'ten 6'ya çıkardık
      const size = Math.max(16, baseSize); // Minimum 16px (önceden 8px)
      const color = getMagnitudeColor(magnitude);
      
      // Custom icon oluştur
      const customIcon = L.divIcon({
        className: 'earthquake-marker',
        html: `
          <div style="
            width: ${size}px;
            height: ${size}px;
            background-color: ${color};
            background: radial-gradient(circle, ${color} 0%, ${color}bb 100%);
            border: 3px solid white;
            border-radius: 50%;
            box-shadow: 0 4px 12px rgba(0,0,0,0.4);
            display: flex;
            align-items: center;
            justify-content: center;
            color: white;
            font-size: ${Math.max(10, size/3.5)}px;
            font-weight: bold;
            text-shadow: 1px 1px 3px rgba(0,0,0,0.8);
            transition: all 0.3s ease;
            cursor: pointer;
          ">
            ${magnitude.toFixed(1)}
          </div>
        `,
        iconSize: [size + 6, size + 6], // Border için ek alan
        iconAnchor: [(size + 6)/2, (size + 6)/2]
      });
      
      // Popup içeriği
      const popupContent = `
        <div class="earthquake-popup">
          <div class="popup-header">
            <span class="magnitude-badge" style="background-color: ${color}">
              ${magnitude.toFixed(1)}
            </span>
            <strong>${earthquake.location}</strong>
          </div>
          
          <div class="popup-content">
            <div class="popup-row">
              <span class="popup-label">📅 Tarih:</span>
              <span>${new Date(earthquake.time).toLocaleDateString('tr-TR')}</span>
            </div>
            
            <div class="popup-row">
              <span class="popup-label">🕒 Saat:</span>
              <span>${new Date(earthquake.time).toLocaleTimeString('tr-TR')}</span>
            </div>
            
            <div class="popup-row">
              <span class="popup-label">📏 Derinlik:</span>
              <span>${earthquake.depth} km</span>
            </div>
            
            <div class="popup-row">
              <span class="popup-label">🌐 Koordinat:</span>
              <span>${lat.toFixed(4)}, ${lng.toFixed(4)}</span>
            </div>
            
            ${earthquake.region ? `
              <div class="popup-row">
                <span class="popup-label">🗺️ Bölge:</span>
                <span>${earthquake.region}</span>
              </div>
            ` : ''}
          </div>
        </div>
      `;
      
      // Marker oluştur
      const marker = L.marker([lat, lng], { 
        icon: customIcon,
        title: `${magnitude.toFixed(1)} - ${earthquake.location}`,
        magnitude: magnitude // Clustering için magnitude bilgisi
      });
      
      marker.bindPopup(popupContent, {
        maxWidth: 300,
        className: 'custom-popup'
      });
      
      // Click efekti
      marker.on('click', function() {
        this.openPopup();
      });
      
      // Hover efekti - marker büyütme
      marker.on('mouseover', function(e) {
        const markerElement = e.target._icon.querySelector('div');
        if (markerElement) {
          markerElement.style.transform = 'scale(1.2)';
          markerElement.style.zIndex = '1000';
        }
      });
      
      marker.on('mouseout', function(e) {
        const markerElement = e.target._icon.querySelector('div');
        if (markerElement) {
          markerElement.style.transform = 'scale(1)';
          markerElement.style.zIndex = 'auto';
        }
      });
      
      markersGroup.addLayer(marker);
    });
    
    // Haritayı tüm marker'ları gösterecek şekilde ayarla
    if (earthquakes.length > 0 && markersGroup.getLayers) {
      try {
        const layers = markersGroup.getLayers();
        if (layers.length > 0) {
          const group = new L.featureGroup(layers);
          if (group.getBounds().isValid()) {
            map.fitBounds(group.getBounds().pad(0.1));
          }
        }
      } catch (error) {
        console.log('Bounds ayarlama hatası:', error);
      }
    }
    
    console.log(`${earthquakes.length} marker eklendi, clustering: ${markersGroup._markerCluster ? 'aktif' : 'pasif'}`);
  }
  
  // Harita kontrolları
  function zoomToTurkey() {
    if (map) {
      map.setView([39.0, 35.0], 6);
    }
  }
  
  function zoomToEarthquakes() {
    if (map && earthquakes.length > 0) {
      updateMarkers();
    }
  }
</script>

<div class="map-container">
  <div class="map-header">
    <h3>🗺️ Canlı Deprem Haritası</h3>
    <div class="map-controls">
      <button on:click={zoomToTurkey} class="map-btn">
        🇹🇷 Türkiye
      </button>
      <button on:click={zoomToEarthquakes} class="map-btn">
        🎯 Depremleri Göster
      </button>
    </div>
  </div>
  
  <div class="map-legend">
    <div class="legend-item">
      <div class="legend-color" style="background-color: #4caf50"></div>
      <span>&lt; 3.0</span>
    </div>
    <div class="legend-item">
      <div class="legend-color" style="background-color: #ffeb3b"></div>
      <span>3.0 - 3.9</span>
    </div>
    <div class="legend-item">
      <div class="legend-color" style="background-color: #ffa726"></div>
      <span>4.0 - 4.9</span>
    </div>
    <div class="legend-item">
      <div class="legend-color" style="background-color: #ff4757"></div>
      <span>≥ 5.0</span>
    </div>
  </div>
  
  <div bind:this={mapContainer} class="map"></div>
  
  <div class="map-info">
    <p>📍 {earthquakes.length} deprem gösteriliyor</p>
    <p>💡 Marker'lar üzerine tıklayarak detay bilgileri görebilirsiniz</p>
    <p>🔗 Yakın depremler uzaklaştıkça otomatik olarak birleşir</p>
  </div>
</div>

<style>
  .map-container {
    background: white;
    border-radius: 15px;
    padding: 20px;
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
    margin: 20px 0;
  }
  
  .map-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
    flex-wrap: wrap;
    gap: 10px;
  }
  
  .map-header h3 {
    margin: 0;
    color: #2c3e50;
    font-size: 1.4rem;
  }
  
  .map-controls {
    display: flex;
    gap: 10px;
  }
  
  .map-btn {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border: none;
    padding: 8px 16px;
    border-radius: 20px;
    cursor: pointer;
    font-size: 0.9rem;
    transition: all 0.3s ease;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
  }
  
  .map-btn:hover {
    transform: translateY(-2px);
    box-shadow: 0 6px 20px rgba(0, 0, 0, 0.2);
  }
  
  .map-legend {
    display: flex;
    justify-content: center;
    gap: 20px;
    margin-bottom: 15px;
    flex-wrap: wrap;
  }
  
  .legend-item {
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 0.9rem;
  }
  
  .legend-color {
    width: 16px;
    height: 16px;
    border-radius: 50%;
    border: 2px solid white;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
  }
  
  .map {
    height: 500px;
    width: 100%;
    border-radius: 10px;
    border: 2px solid #e9ecef;
    overflow: hidden;
  }
  
  .map-info {
    margin-top: 15px;
    text-align: center;
    color: #666;
    font-size: 0.9rem;
  }
  
  .map-info p {
    margin: 5px 0;
  }
  
  /* Global stiller popup için */
  :global(.custom-popup .leaflet-popup-content-wrapper) {
    border-radius: 10px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }
  
  /* Cluster marker stilleri */
  :global(.marker-cluster) {
    border-radius: 50% !important;
    text-align: center !important;
  }
  
  :global(.marker-cluster div) {
    border-radius: 50% !important;
    font-family: inherit !important;
    text-shadow: 1px 1px 2px rgba(0,0,0,0.7) !important;
  }
  
  :global(.marker-cluster-small) {
    transform: scale(1);
    transition: transform 0.3s ease;
  }
  
  :global(.marker-cluster-medium) {
    transform: scale(1);
    transition: transform 0.3s ease;
  }
  
  :global(.marker-cluster-large) {
    transform: scale(1);
    transition: transform 0.3s ease;
  }
  
  /* :global(.marker-cluster:hover) {
    transform: scale(1.1) !important;
  } */
  
  /* Earthquake marker hover efekti */
  :global(.earthquake-marker) {
    cursor: pointer;
  }
  
  :global(.earthquake-popup) {
    font-family: inherit;
  }
  
  :global(.popup-header) {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 10px;
    padding-bottom: 8px;
    border-bottom: 1px solid #eee;
  }
  
  :global(.magnitude-badge) {
    color: white;
    padding: 4px 8px;
    border-radius: 12px;
    font-weight: bold;
    font-size: 0.9rem;
  }
  
  :global(.popup-content) {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  
  :global(.popup-row) {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  :global(.popup-label) {
    font-weight: 600;
    color: #495057;
    font-size: 0.85rem;
  }
  
  @media (max-width: 768px) {
    .map-container {
      padding: 15px;
    }
    
    .map-header {
      flex-direction: column;
      text-align: center;
    }
    
    .map {
      height: 400px;
    }
    
    .map-legend {
      justify-content: space-around;
      gap: 10px;
    }
    
    .legend-item {
      font-size: 0.8rem;
    }
  }
</style>
