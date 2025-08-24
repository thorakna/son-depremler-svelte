<script>
  // Props
  export let size = '60px';
  export let color = '#667eea';
</script>

<div class="loading-container">
  <div class="loading-spinner" style="--size: {size}; --color: {color}">
    <div></div>
    <div></div>
    <div></div>
    <div></div>
  </div>
  <p class="loading-text">Deprem verileri yükleniyor...</p>
</div>

<style>
  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
  }

  .loading-spinner {
    display: inline-block;
    position: relative;
    width: var(--size);
    height: var(--size);
    margin-bottom: 20px;
  }

  .loading-spinner div {
    box-sizing: border-box;
    display: block;
    position: absolute;
    width: calc(var(--size) * 0.8);
    height: calc(var(--size) * 0.8);
    margin: calc(var(--size) * 0.1);
    border: calc(var(--size) * 0.1) solid var(--color);
    border-radius: 50%;
    animation: loading-spin 1.2s cubic-bezier(0.5, 0, 0.5, 1) infinite;
    border-color: var(--color) transparent transparent transparent;
  }

  .loading-spinner div:nth-child(1) {
    animation-delay: -0.45s;
  }

  .loading-spinner div:nth-child(2) {
    animation-delay: -0.3s;
  }

  .loading-spinner div:nth-child(3) {
    animation-delay: -0.15s;
  }

  @keyframes loading-spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .loading-text {
    color: #666;
    font-size: 1.1rem;
    margin: 0;
    text-align: center;
    animation: loading-pulse 1.5s ease-in-out infinite alternate;
  }

  @keyframes loading-pulse {
    from {
      opacity: 0.6;
    }
    to {
      opacity: 1;
    }
  }

  /* Daha güzel bir alternatif yükleyici */
  .loading-spinner.earthquake-style {
    width: var(--size);
    height: var(--size);
    position: relative;
  }

  .loading-spinner.earthquake-style::before {
    content: '🌍';
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: calc(var(--size) * 0.4);
    animation: earthquake-shake 0.5s ease-in-out infinite alternate;
  }

  @keyframes earthquake-shake {
    0% { transform: translate(-50%, -50%) translate(0px, 0px) rotate(0deg); }
    10% { transform: translate(-50%, -50%) translate(-1px, -2px) rotate(-1deg); }
    20% { transform: translate(-50%, -50%) translate(-3px, 0px) rotate(1deg); }
    30% { transform: translate(-50%, -50%) translate(3px, 2px) rotate(0deg); }
    40% { transform: translate(-50%, -50%) translate(1px, -1px) rotate(1deg); }
    50% { transform: translate(-50%, -50%) translate(-1px, 2px) rotate(-1deg); }
    60% { transform: translate(-50%, -50%) translate(-3px, 1px) rotate(0deg); }
    70% { transform: translate(-50%, -50%) translate(3px, 1px) rotate(-1deg); }
    80% { transform: translate(-50%, -50%) translate(-1px, -1px) rotate(1deg); }
    90% { transform: translate(-50%, -50%) translate(1px, 2px) rotate(0deg); }
    100% { transform: translate(-50%, -50%) translate(1px, -2px) rotate(-1deg); }
  }
</style>
