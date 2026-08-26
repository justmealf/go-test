include backend/.env
export

migrate-up:
	podman-compose --env-file backend/.env exec backend ./main -action=up

migrate-down:
	podman-compose exec backend ./main -action=down

run-backend:
	cd backend && go run cmd/api/main.go

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down -v