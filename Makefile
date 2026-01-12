.PHONY: help run run-be run-fe down down-be down-fe build build-be build-fe clean logs status

# Mặc định hiển thị help
.DEFAULT_GOAL := help

# Màu sắc cho terminal
GREEN  := \033[0;32m
YELLOW := \033[0;33m
RED    := \033[0;31m
NC     := \033[0m # No Color

help: ## Hiển thị danh sách các lệnh có sẵn
	@echo "$(GREEN)═══════════════════════════════════════════$(NC)"
	@echo "$(GREEN)        Chat Application - Makefile        $(NC)"
	@echo "$(GREEN)═══════════════════════════════════════════$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}'
	@echo ""

run: ## Khởi động toàn bộ ứng dụng (MongoDB + Backend + Frontend)
	@echo "$(GREEN)🚀 Đang khởi động ứng dụng chat...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✅ Ứng dụng đã khởi động thành công!$(NC)"
	@echo ""
	@echo "$(YELLOW)📍 Các địa chỉ truy cập:$(NC)"
	@echo "   Frontend:  http://localhost:3000"
	@echo "   Backend:   http://localhost:8080"
	@echo "   MongoDB:   mongodb://localhost:27017"
	@echo ""
	@echo "$(YELLOW)💡 Sử dụng 'make logs' để xem logs$(NC)"
	@echo "$(YELLOW)💡 Sử dụng 'make down' để tắt ứng dụng$(NC)"

run-be: ## Khởi động Backend + MongoDB only
	@echo "$(GREEN)🚀 Đang khởi động Backend + MongoDB...$(NC)"
	@docker-compose up -d mongodb backend
	@echo "$(GREEN)✅ Backend đã khởi động!$(NC)"
	@echo ""
	@echo "$(YELLOW)📍 Địa chỉ truy cập:$(NC)"
	@echo "   Backend:   http://localhost:8080"
	@echo "   MongoDB:   mongodb://localhost:27017"

run-fe: ## Khởi động Frontend only
	@echo "$(GREEN)🚀 Đang khởi động Frontend...$(NC)"
	@docker-compose up -d frontend
	@echo "$(GREEN)✅ Frontend đã khởi động!$(NC)"
	@echo ""
	@echo "$(YELLOW)📍 Địa chỉ truy cập:$(NC)"
	@echo "   Frontend:  http://localhost:3000"

down: ## Tắt toàn bộ ứng dụng
	@echo "$(RED)🛑 Đang tắt ứng dụng chat...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✅ Ứng dụng đã tắt!$(NC)"

down-be: ## Tắt Backend + MongoDB
	@echo "$(RED)🛑 Đang tắt Backend + MongoDB...$(NC)"
	@docker-compose stop backend mongodb
	@docker-compose rm -f backend mongodb
	@echo "$(GREEN)✅ Backend đã tắt!$(NC)"

down-fe: ## Tắt Frontend
	@echo "$(RED)🛑 Đang tắt Frontend...$(NC)"
	@docker-compose stop frontend
	@docker-compose rm -f frontend
	@echo "$(GREEN)✅ Frontend đã tắt!$(NC)"

build: ## Build lại toàn bộ images (Backend + Frontend)
	@echo "$(GREEN)🔨 Đang build lại toàn bộ images...$(NC)"
	@docker-compose build --no-cache
	@echo "$(GREEN)✅ Build hoàn tất!$(NC)"

build-be: ## Build Backend image only
	@echo "$(GREEN)🔨 Đang build Backend image...$(NC)"
	@docker-compose build --no-cache backend
	@echo "$(GREEN)✅ Backend build hoàn tất!$(NC)"

build-fe: ## Build Frontend image only
	@echo "$(GREEN)🔨 Đang build Frontend image...$(NC)"
	@docker-compose build --no-cache frontend
	@echo "$(GREEN)✅ Frontend build hoàn tất!$(NC)"

restart: ## Khởi động lại toàn bộ ứng dụng
	@echo "$(YELLOW)🔄 Đang khởi động lại...$(NC)"
	@make down
	@make run

restart-be: ## Khởi động lại Backend + MongoDB
	@echo "$(YELLOW)🔄 Đang khởi động lại Backend...$(NC)"
	@make down-be
	@make run-be

restart-fe: ## Khởi động lại Frontend
	@echo "$(YELLOW)🔄 Đang khởi động lại Frontend...$(NC)"
	@make down-fe
	@make run-fe

rebuild-be: ## Build lại và khởi động Backend
	@echo "$(YELLOW)🔄 Build lại và khởi động Backend...$(NC)"
	@make down-be
	@make build-be
	@make run-be

rebuild-fe: ## Build lại và khởi động Frontend
	@echo "$(YELLOW)🔄 Build lại và khởi động Frontend...$(NC)"
	@make down-fe
	@make build-fe
	@make run-fe

clean: ## Xóa toàn bộ (containers + volumes + images)
	@echo "$(RED)🗑️  Đang xóa toàn bộ...$(NC)"
	@docker-compose down -v --rmi all
	@echo "$(GREEN)✅ Đã xóa sạch!$(NC)"

logs: ## Xem logs của tất cả services
	@docker-compose logs -f

logs-backend: ## Xem logs của Backend
	@docker-compose logs -f backend

logs-frontend: ## Xem logs của Frontend
	@docker-compose logs -f frontend

logs-mongodb: ## Xem logs của MongoDB
	@docker-compose logs -f mongodb

status: ## Kiểm tra trạng thái các services
	@echo "$(GREEN)📊 Trạng thái các services:$(NC)"
	@echo ""
	@docker-compose ps

shell-backend: ## Vào shell của Backend container
	@docker exec -it chat-backend sh

shell-mongodb: ## Vào MongoDB shell
	@docker exec -it chat-mongodb mongosh chatdb

dev-frontend: ## Chạy Frontend ở chế độ development (không dùng Docker)
	@echo "$(GREEN)🔧 Khởi động Frontend dev server...$(NC)"
	@cd fe && npm install && npm run dev

dev-backend: ## Chạy Backend ở chế độ development (không dùng Docker)
	@echo "$(GREEN)🔧 Khởi động Backend dev server...$(NC)"
	@cd be && go mod download && go run cmd/server/main.go

test-connection: ## Test kết nối đến các services
	@echo "$(GREEN)🔍 Kiểm tra kết nối...$(NC)"
	@echo ""
	@echo -n "Frontend:  "
	@curl -s -o /dev/null -w "%{http_code}" http://localhost:3000 | grep -q "200" && echo "$(GREEN)✓ OK$(NC)" || echo "$(RED)✗ Failed$(NC)"
	@echo -n "Backend:   "
	@curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/health | grep -q "200" && echo "$(GREEN)✓ OK$(NC)" || echo "$(RED)✗ Failed$(NC)"
	@echo -n "MongoDB:   "
	@docker exec chat-mongodb mongosh --quiet --eval "db.adminCommand('ping').ok" chatdb 2>/dev/null | grep -q "1" && echo "$(GREEN)✓ OK$(NC)" || echo "$(RED)✗ Failed$(NC)"
