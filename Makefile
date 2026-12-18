-include .env
export

.PHONY: migrate-up migrate-down migrate-version seed-rewards

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-version:
	migrate -path migrations -database "$(DATABASE_URL)" version

seed-rewards:
	./scripts/seed_rewards.sh
