@echo off
echo ========================================
echo   Son Depremler Uygulamasi Baslatiyor
echo ========================================
echo.

echo 🚀 API sunucusu baslatiliyor (Port 3001)...
start cmd /c "cd api && npm start"

timeout /t 3 /nobreak > nul

echo 🌐 Frontend sunucusu baslatiliyor (Port 3000)...
start cmd /c "npm run dev"

timeout /t 2 /nobreak > nul

echo.
echo ✅ Uygulamalar baslatildi!
echo.
echo 📊 API: http://localhost:3001
echo 🌍 Frontend: http://localhost:3000
echo.
echo CTRL+C ile durdurabilirsiniz
pause
