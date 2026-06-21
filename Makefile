migrate-up:
	docker compose run --rm migrate \
	-path=/migrations \
	-database "postgres://postgres:postgres@postgres:5432/authdb?sslmode=disable" \
	up

migrate-down:
	docker compose run --rm migrate \
	-path=/migrations \
	-database "postgres://postgres:postgres@postgres:5432/authdb?sslmode=disable" \
	down 1