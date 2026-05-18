include .env
export

db-up:
	migrate -database "${DB_CONN_LOCAL}" -path ./migrations up