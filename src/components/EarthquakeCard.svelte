<script>
  export let earthquake;
  export let index;
  export let getMagnitudeColor;

  // Zaman formatını düzenleme
  function formatTime(dateString) {
    try {
      const date = new Date(dateString);
      return date.toLocaleString('tr-TR');
    } catch {
      return dateString;
    }
  }

  // Derinlik rengini belirleme
  function getDepthColor(depth) {
    const d = parseFloat(depth) || 0;
    if (d < 10) return '#4caf50';
    if (d < 50) return '#ffeb3b';
    if (d < 100) return '#ffa726';
    return '#ff4757';
  }

  // Büyüklük değerini sayıya çevirme
  $: magnitude = parseFloat(earthquake.magnitude || 0);
  $: depth = parseFloat(earthquake.depth || 0);
</script>

<div class="earthquake-card" style="--magnitude-color: {getMagnitudeColor(magnitude)}">
  <div class="card-header">
    <div class="magnitude" style="background-color: {getMagnitudeColor(magnitude)}">
      {magnitude.toFixed(1)}
    </div>
    <div class="location">
      <h3>{earthquake.location || 'Bilinmeyen Konum'}</h3>
      <p class="time">{formatTime(earthquake.time || earthquake.date)}</p>
    </div>
  </div>

  <div class="card-body">
    <div class="detail-row">
      <span class="detail-label">📍 Konum:</span>
      <span class="detail-value">{earthquake.location || 'Belirtilmemiş'}</span>
    </div>

    <div class="detail-row">
      <span class="detail-label">⏰ Zaman:</span>
      <span class="detail-value">{formatTime(earthquake.time || earthquake.date)}</span>
    </div>

    <div class="detail-row">
      <span class="detail-label">📏 Derinlik:</span>
      <span class="detail-value" style="color: {getDepthColor(depth)}">
        {depth.toFixed(1)} km
      </span>
    </div>

    {#if earthquake.coordinates || (earthquake.latitude && earthquake.longitude)}
      <div class="detail-row">
        <span class="detail-label">🌐 Koordinat:</span>
        <span class="detail-value coordinates">
          {earthquake.latitude || earthquake.coordinates?.latitude || 'N/A'}, 
          {earthquake.longitude || earthquake.coordinates?.longitude || 'N/A'}
        </span>
      </div>
    {/if}

    {#if earthquake.region}
      <div class="detail-row">
        <span class="detail-label">🗺️ Bölge:</span>
        <span class="detail-value">{earthquake.region}</span>
      </div>
    {/if}
  </div>

  <div class="card-footer">
    <div class="magnitude-indicator">
      <div class="magnitude-scale">
        <div class="magnitude-fill" style="width: {Math.min(magnitude * 20, 100)}%; background: {getMagnitudeColor(magnitude)}"></div>
      </div>
      <span class="scale-label">Büyüklük Ölçeği</span>
    </div>
  </div>
</div>

<style>
  .earthquake-card {
    background: white;
    border-radius: 15px;
    padding: 20px;
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
    transition: transform 0.3s ease, box-shadow 0.3s ease;
    border-left: 4px solid var(--magnitude-color);
    position: relative;
    overflow: hidden;
  }

  .earthquake-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 15px 35px rgba(0, 0, 0, 0.15);
  }

  .earthquake-card::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 3px;
    background: linear-gradient(90deg, var(--magnitude-color), transparent);
  }

  .card-header {
    display: flex;
    align-items: flex-start;
    margin-bottom: 20px;
    gap: 15px;
  }

  .magnitude {
    background: var(--magnitude-color);
    color: white;
    font-size: 1.5rem;
    font-weight: bold;
    padding: 10px;
    border-radius: 12px;
    min-width: 60px;
    text-align: center;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
  }

  .location {
    flex: 1;
  }

  .location h3 {
    margin: 0 0 5px 0;
    color: #2c3e50;
    font-size: 1.2rem;
    line-height: 1.3;
  }

  .time {
    margin: 0;
    color: #7f8c8d;
    font-size: 0.9rem;
  }

  .card-body {
    margin-bottom: 20px;
  }

  .detail-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    padding: 8px;
    background: #f8f9fa;
    border-radius: 8px;
  }

  .detail-label {
    font-weight: 600;
    color: #495057;
    font-size: 0.9rem;
  }

  .detail-value {
    color: #2c3e50;
    font-weight: 500;
    text-align: right;
    font-size: 0.9rem;
  }

  .coordinates {
    font-family: monospace;
    font-size: 0.8rem;
  }

  .card-footer {
    border-top: 1px solid #e9ecef;
    padding-top: 15px;
  }

  .magnitude-indicator {
    text-align: center;
  }

  .magnitude-scale {
    background: #e9ecef;
    height: 8px;
    border-radius: 4px;
    overflow: hidden;
    margin-bottom: 8px;
    position: relative;
  }

  .magnitude-fill {
    height: 100%;
    border-radius: 4px;
    transition: width 0.5s ease;
    position: relative;
  }

  .magnitude-fill::after {
    content: '';
    position: absolute;
    top: 0;
    right: 0;
    bottom: 0;
    width: 3px;
    background: rgba(255, 255, 255, 0.5);
    border-radius: 0 4px 4px 0;
  }

  .scale-label {
    font-size: 0.8rem;
    color: #6c757d;
    font-weight: 500;
  }

  @media (max-width: 480px) {
    .earthquake-card {
      padding: 15px;
    }

    .card-header {
      flex-direction: column;
      align-items: center;
      text-align: center;
    }

    .magnitude {
      margin-bottom: 10px;
    }

    .detail-row {
      flex-direction: column;
      align-items: flex-start;
      gap: 5px;
    }

    .detail-value {
      text-align: left;
    }
  }
</style>
