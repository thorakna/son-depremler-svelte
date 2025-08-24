@echo off
echo ========================================
echo   Go API + Frontend Baslatiyor
echo ========================================
echo.

echo 🚀 Go API sunucusu baslatiliyor (Port 3002)...
start cmd /c "cd api-go && go run main.go"

timeout /t 3 /nobreak > nul

echo 🌐 Frontend sunucusu baslatiliyor (Port 3000)...
start cmd /c "npm run dev"

timeout /t 2 /nobreak > nul

echo.
echo ✅ Uygulamalar baslatildi!
echo.
echo 📊 Go API: http://localhost:3002
echo 🌍 Frontend: http://localhost:3000
echo.
echo Frontend Go API'sini kullanacak sekilde yapilandirildi
echo CTRL+C ile durdurabilirsiniz
pause
