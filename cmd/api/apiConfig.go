package main

import (
	"database/sql"
	"sync/atomic"

	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/google/uuid"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	dbConn         *sql.DB
	platform       string
	jwtSecret      string
	adminUserIDs   map[uuid.UUID]struct{}
	trustProxy     bool
	rateLimiter    *ipRateLimiter
}
