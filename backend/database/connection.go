package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// Connect establishes database connection
func Connect() error {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "neolibreread")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	// First, try to connect to the target database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Try to ping the target database
	if err = DB.Ping(); err != nil {
		log.Printf("Target database '%s' not found, attempting to create it...", dbName)

		// Close the current connection
		DB.Close()

		// Connect to the default postgres database to create our target database
		defaultDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
			dbHost, dbPort, dbUser, dbPassword, dbSSLMode)

		defaultDB, err := sql.Open("postgres", defaultDSN)
		if err != nil {
			return fmt.Errorf("failed to connect to default postgres database: %w", err)
		}
		defer defaultDB.Close()

		// Create the target database
		createDBQuery := fmt.Sprintf("CREATE DATABASE %s", dbName)
		_, err = defaultDB.Exec(createDBQuery)
		if err != nil {
			// Check if database already exists
			if err.Error() != fmt.Sprintf(`pq: database "%s" already exists`, dbName) {
				return fmt.Errorf("failed to create database '%s': %w", dbName, err)
			}
		}

		log.Printf("Database '%s' created successfully", dbName)

		// Now connect to the newly created database
		DB, err = sql.Open("postgres", dsn)
		if err != nil {
			return fmt.Errorf("failed to open newly created database: %w", err)
		}

		if err = DB.Ping(); err != nil {
			return fmt.Errorf("failed to ping newly created database: %w", err)
		}
	}

	log.Println("Database connected successfully")
	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// CreateTables creates all necessary database tables
func CreateTables() error {
	// Create users table
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(50) PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(20) NOT NULL DEFAULT 'user',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Create resources table
	resourcesTable := `
	CREATE TABLE IF NOT EXISTS resources (
		id VARCHAR(50) PRIMARY KEY,
		title VARCHAR(200) NOT NULL,
		author VARCHAR(100) NOT NULL,
		publication_date DATE NOT NULL,
		type VARCHAR(10) NOT NULL,
		tags TEXT[],
		description TEXT NOT NULL,
		url TEXT NOT NULL,
		uploader VARCHAR(50) REFERENCES users(username) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (uploader) REFERENCES users(username) ON DELETE CASCADE
	);`

	// Create reports table
	reportsTable := `
	CREATE TABLE IF NOT EXISTS reports (
		id VARCHAR(50) PRIMARY KEY,
		title VARCHAR(200) NOT NULL,
		generated_by VARCHAR(50) NOT NULL,
		date_from DATE NOT NULL,
		date_to DATE NOT NULL,
		format VARCHAR(10) NOT NULL,
		resource_ids TEXT[],
		file_path TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (generated_by) REFERENCES users(username) ON DELETE CASCADE
	);`

	// Create indexes for better performance
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_resources_uploader ON resources(uploader);`,
		`CREATE INDEX IF NOT EXISTS idx_resources_type ON resources(type);`,
		`CREATE INDEX IF NOT EXISTS idx_resources_title ON resources(title);`,
		`CREATE INDEX IF NOT EXISTS idx_resources_created_at ON resources(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);`,
	}

	// Execute table creation
	tables := []string{usersTable, resourcesTable, reportsTable}
	for _, table := range tables {
		if _, err := DB.Exec(table); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	// Execute index creation
	for _, index := range indexes {
		if _, err := DB.Exec(index); err != nil {
			log.Printf("Warning: failed to create index: %v", err)
		}
	}

	log.Println("Database tables created successfully")
	return nil
}

// CreateAdminUser creates a default admin user if one doesn't exist
func CreateAdminUser() error {
	// Check if admin user already exists
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check for admin users: %w", err)
	}

	// If admin user already exists, return
	if count > 0 {
		log.Println("Admin user already exists")
		return nil
	}

	// Create default admin user
	adminQuery := `
		INSERT INTO users (id, username, email, password_hash, role) 
		VALUES ($1, $2, $3, $4, $5)
	`

	// Using a simple hash for now - in production, use proper password hashing
	adminID := "admin-001"
	adminUsername := "admin"
	adminEmail := "admin@neolibreread.com"
	adminPasswordHash := "$argon2id$v=19$m=65536,t=3,p=2$YNZ2FpjMHpXcBgsVGpy2IQ$WV5RGTVlooaSNs5YR931dskU/xVPiN5BB5tjz0wslYE" // password: admin123
	adminRole := "admin"

	_, err = DB.Exec(adminQuery, adminID, adminUsername, adminEmail, adminPasswordHash, adminRole)
	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	log.Println("Default admin user created successfully (username: admin, password: password)")
	return nil
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
