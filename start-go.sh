#!/bin/bash

echo "========================================"
echo "   Go API + Frontend Başlatıyor"
echo "========================================"
echo

# Renk kodları
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Dependency kontrolü
check_dependencies() {
    echo -e "${YELLOW}📦 Bağımlılıklar kontrol ediliyor...${NC}"
    
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go bulunamadı! Lütfen Go yükleyin.${NC}"
        exit 1
    fi
    
    if ! command -v node &> /dev/null; then
        echo -e "${RED}❌ Node.js bulunamadı! Lütfen Node.js yükleyin.${NC}"
        exit 1
    fi
    
    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}📦 npm paketleri yükleniyor...${NC}"
        npm install
    fi
    
    echo -e "${GREEN}✅ Bağımlılıklar hazır!${NC}"
    echo
}

# Cleanup function
cleanup() {
    echo
    echo -e "${YELLOW}🛑 Uygulamalar durduruluyor...${NC}"
    # Kill background processes
    jobs -p | xargs -r kill
    echo -e "${GREEN}✅ Temizlik tamamlandı!${NC}"
    exit 0
}

# Trap CTRL+C
trap cleanup SIGINT

# Ana fonksiyon
main() {
    check_dependencies
    
    echo -e "${BLUE}🚀 Go API sunucusu başlatılıyor (Port 3002)...${NC}"
    cd api-go && go run main.go &
    GO_PID=$!
    cd ..
    
    # Go API'nin başlamasını bekle
    sleep 3
    
    echo -e "${BLUE}🌐 Frontend sunucusu başlatılıyor (Port 3000)...${NC}"
    npm run dev &
    FRONTEND_PID=$!
    
    # Frontend'in başlamasını bekle
    sleep 2
    
    echo
    echo -e "${GREEN}✅ Uygulamalar başlatıldı!${NC}"
    echo
    echo -e "${BLUE}📊 Go API: ${NC}http://localhost:3002"
    echo -e "${BLUE}🌍 Frontend: ${NC}http://localhost:3000"
    echo
    echo -e "${YELLOW}ℹ️  Frontend Go API'sini kullanacak şekilde yapılandırıldı${NC}"
    echo -e "${YELLOW}ℹ️  CTRL+C ile durdurun${NC}"
    echo
    
    # Browser'ı aç (opsiyonel)
    if command -v xdg-open &> /dev/null; then
        sleep 5 && xdg-open http://localhost:3000 &
    elif command -v open &> /dev/null; then
        sleep 5 && open http://localhost:3000 &
    fi
    
    # Uygulamaların çalışmasını bekle
    wait
}

# Script'i çalıştır
main
