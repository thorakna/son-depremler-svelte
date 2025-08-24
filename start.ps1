# Son Depremler Uygulaması Başlatıcı
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "   Son Depremler Uygulaması Başlatıyor" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "🚀 API sunucusu başlatılıyor (Port 3001)..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd api; npm start"

Start-Sleep -Seconds 3

Write-Host "🌐 Frontend sunucusu başlatılıyor (Port 3000)..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "npm run dev"

Start-Sleep -Seconds 2

Write-Host ""
Write-Host "✅ Uygulamalar başlatıldı!" -ForegroundColor Green
Write-Host ""
Write-Host "📊 API: http://localhost:3001" -ForegroundColor Blue
Write-Host "🌍 Frontend: http://localhost:3000" -ForegroundColor Blue
Write-Host ""
Write-Host "CTRL+C ile durdurabilirsiniz" -ForegroundColor Gray

Read-Host "Çıkmak için Enter'a basın"
