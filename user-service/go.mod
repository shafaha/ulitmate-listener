module github.com/ultimate-listener/user-service

go 1.23.0

toolchain go1.23.10

replace github.com/go-lib => ../../go-lib

require (
	github.com/go-lib v0.0.0-00010101000000-000000000000
	github.com/gofrs/uuid v4.4.0+incompatible
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/gorilla/mux v1.8.1
	github.com/joho/godotenv v1.5.1
	github.com/lib/pq v1.10.9
	golang.org/x/crypto v0.39.0
)
