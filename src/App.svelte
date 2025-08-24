<script>
  import { onMount } from 'svelte';
  import EarthquakeCard from './components/EarthquakeCard.svelte';
  import EarthquakeMap from './components/EarthquakeMap.svelte';
  import LoadingSpinner from './components/LoadingSpinner.svelte';

  let earthquakes = [];
  let loading = true;
  let error = null;
  let lastUpdate = null;

  // Deprem verilerini çeken fonksiyon
  async function fetchEarthquakes() {
    try {
      loading = true;
      error = null;
      
      // Kandilli API'sinden veri çek
      const response = await fetch('http://localhost:3002/api/earthquakes');
      
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      
      const result = await response.json();
      
      if (!result.success) {
        throw new Error(result.error || 'API hatası');
      }
      
      earthquakes = result.data || [];
      lastUpdate = new Date().toLocaleString('tr-TR');
      
      console.log(`${earthquakes.length} deprem verisi yüklendi`);
      
    } catch (err) {
      error = err.message;
      console.error('Deprem verileri çekilirken hata oluştu:', err);
    } finally {
      loading = false;
    }
  }

  // Sayfa yüklendiğinde verileri çek
  onMount(() => {
    fetchEarthquakes();
  });

  // Verileri yenileme fonksiyonu
  function refreshData() {
    fetchEarthquakes();
  }

  // Büyüklüğe göre renk belirleme
  function getMagnitudeColor(magnitude) {
    if (magnitude >= 5.0) return '#ff4757'; // Kırmızı - Büyük
    if (magnitude >= 4.0) return '#ffa726'; // Turuncu - Orta
    if (magnitude >= 3.0) return '#ffeb3b'; // Sarı - Küçük
    return '#4caf50'; // Yeşil - Çok küçük
  }
</script>

<main>
  <header>
    <h1>🌍 Son Depremler</h1>
    <p>Kandilli Rasathanesi - KOERI verilerinden güncel deprem bilgileri</p>
    
    {#if lastUpdate}
      <p class="last-update">Son güncelleme: {lastUpdate}</p>
    {/if}
    
    <button on:click={refreshData} disabled={loading} class="refresh-btn">
      {loading ? 'Yenileniyor...' : '🔄 Yenile'}
    </button>
  </header>

  <div class="content">
    {#if loading}
      <LoadingSpinner />
    {:else if error}
      <div class="error">
        <h3>❌ Hata Oluştu</h3>
        <p>{error}</p>
        <button on:click={refreshData} class="retry-btn">Tekrar Dene</button>
      </div>
    {:else if earthquakes.length === 0}
      <div class="no-data">
        <h3>📊 Veri Bulunamadı</h3>
        <p>Şu anda gösterilecek deprem verisi bulunmuyor.</p>
      </div>
    {:else}
      <div class="stats">
        <div class="stat-card">
          <span class="stat-number">{earthquakes.length}</span>
          <span class="stat-label">Toplam Deprem</span>
        </div>
        <div class="stat-card">
          <span class="stat-number">
            {Math.max(...earthquakes.map(eq => parseFloat(eq.magnitude || 0))).toFixed(1)}
          </span>
          <span class="stat-label">En Büyük Büyüklük</span>
        </div>
      </div>

      <!-- Canlı Deprem Haritası -->
      <EarthquakeMap {earthquakes} {getMagnitudeColor} />

      <div class="earthquakes-grid">
        {#each earthquakes as earthquake, index}
          <EarthquakeCard {earthquake} {index} {getMagnitudeColor} />
        {/each}
      </div>
    {/if}
  </div>
</main>

<style>
  main {
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;
  }

  header {
    text-align: center;
    margin-bottom: 40px;
    color: white;
  }

  h1 {
    font-size: 3rem;
    margin-bottom: 10px;
    text-shadow: 2px 2px 4px rgba(0,0,0,0.3);
  }

  header p {
    font-size: 1.2rem;
    opacity: 0.9;
    margin-bottom: 20px;
  }

  .last-update {
    font-size: 0.9rem;
    opacity: 0.7;
    font-style: italic;
  }

  .refresh-btn {
    background: rgba(255, 255, 255, 0.2);
    color: white;
    border: 2px solid rgba(255, 255, 255, 0.3);
    padding: 12px 24px;
    border-radius: 25px;
    cursor: pointer;
    font-size: 1rem;
    transition: all 0.3s ease;
    backdrop-filter: blur(10px);
  }

  .refresh-btn:hover:not(:disabled) {
    background: rgba(255, 255, 255, 0.3);
    transform: translateY(-2px);
  }

  .refresh-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .content {
    background: rgba(255, 255, 255, 0.95);
    border-radius: 20px;
    padding: 30px;
    box-shadow: 0 20px 40px rgba(0,0,0,0.1);
    backdrop-filter: blur(10px);
  }

  .error, .no-data {
    text-align: center;
    padding: 40px;
    color: #666;
  }

  .error h3 {
    color: #ff4757;
    margin-bottom: 15px;
  }

  .retry-btn {
    background: #ff4757;
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 5px;
    cursor: pointer;
    margin-top: 15px;
  }

  .stats {
    display: flex;
    gap: 20px;
    justify-content: center;
    margin-bottom: 30px;
    flex-wrap: wrap;
  }

  .stat-card {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    padding: 20px;
    border-radius: 15px;
    text-align: center;
    min-width: 150px;
    box-shadow: 0 10px 20px rgba(0,0,0,0.1);
  }

  .stat-number {
    display: block;
    font-size: 2rem;
    font-weight: bold;
    margin-bottom: 5px;
  }

  .stat-label {
    font-size: 0.9rem;
    opacity: 0.9;
  }

  .earthquakes-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
    gap: 20px;
    margin-top: 30px;
  }

  @media (max-width: 768px) {
    h1 {
      font-size: 2rem;
    }

    .earthquakes-grid {
      grid-template-columns: 1fr;
    }

    .stats {
      flex-direction: column;
      align-items: center;
    }

    .content {
      padding: 20px;
    }
  }
</style>
