package services

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"neolibreread/models"
	"neolibreread/utils"
	"time"
)

// Service interface defines common CRUD operations
type Service interface {
	Create(entity models.Entity) error
	GetByID(id string) (models.Entity, error)
	Update(id string, entity models.Entity) error
	Delete(id string) error
}

// BaseService provides shared database operations
type BaseService struct {
	db        *sql.DB
	tableName string
}

// NewBaseService creates base service with database connection
func NewBaseService(db *sql.DB, tableName string) *BaseService {
	return &BaseService{
		db:        db,
		tableName: tableName,
	}
}

// UserService handles user database operations
type UserService struct {
	*BaseService
	passwordHasher *utils.PasswordHasher
}

// NewUserService creates user service with database connection
func NewUserService(db *sql.DB) *UserService {
	return &UserService{
		BaseService:    NewBaseService(db, "users"),
		passwordHasher: utils.NewPasswordHasher(),
	}
}

// Create implements Service interface for User
func (s *UserService) Create(entity models.Entity) error {
	user, ok := entity.(*models.User)
	if !ok {
		return fmt.Errorf("invalid entity type")
	}

	if err := user.Validate(); err != nil {
		return err
	}

	user.SetUpdatedAt(time.Now())

	query := `
		INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := s.db.Exec(query, user.ID, user.Username, user.Email,
		user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt)

	return err
}

// GetByID implements Service interface for User
func (s *UserService) GetByID(id string) (models.Entity, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, created_at, updated_at
		FROM users WHERE id = $1`

	row := s.db.QueryRow(query, id)
	err := row.Scan(&user.ID, &user.Username, &user.Email,
		&user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetByUsername provides user-specific functionality
func (s *UserService) GetByUsername(username string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, created_at, updated_at
		FROM users WHERE username = $1`

	row := s.db.QueryRow(query, username)
	err := row.Scan(&user.ID, &user.Username, &user.Email,
		&user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetByEmail provides user-specific functionality
func (s *UserService) GetByEmail(email string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, created_at, updated_at
		FROM users WHERE email = $1`

	row := s.db.QueryRow(query, email)
	err := row.Scan(&user.ID, &user.Username, &user.Email,
		&user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// Update implements Service interface for User
func (s *UserService) Update(id string, entity models.Entity) error {
	user, ok := entity.(*models.User)
	if !ok {
		return fmt.Errorf("invalid entity type")
	}

	if err := user.Validate(); err != nil {
		return err
	}

	user.SetUpdatedAt(time.Now())

	query := `
		UPDATE users 
		SET username = $2, email = $3, password_hash = $4, role = $5, updated_at = $6
		WHERE id = $1`

	_, err := s.db.Exec(query, id, user.Username, user.Email,
		user.PasswordHash, user.Role, user.UpdatedAt)

	return err
}

// UpdateRole provides specific role update functionality
func (s *UserService) UpdateRole(id string, role models.UserRole) error {
	if err := role.Validate(); err != nil {
		return err
	}

	query := `UPDATE users SET role = $2, updated_at = $3 WHERE id = $1`
	_, err := s.db.Exec(query, id, role, time.Now())
	return err
}

// Delete implements Service interface for User
func (s *UserService) Delete(id string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// GetAll provides listing functionality
func (s *UserService) GetAll() ([]*models.User, error) {
	query := `
		SELECT u.id, u.username, u.email, u.password_hash, u.role, u.created_at, u.updated_at,
		       COUNT(r.id) as resources_count
		FROM users u
		LEFT JOIN resources r ON u.username = r.uploader
		GROUP BY u.id, u.username, u.email, u.password_hash, u.role, u.created_at, u.updated_at
		ORDER BY u.created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		var resourcesCount int
		err := rows.Scan(&user.ID, &user.Username, &user.Email,
			&user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt, &resourcesCount)
		if err != nil {
			return nil, err
		}
		// Store the resources count in a custom field for response
		user.ResourcesCount = resourcesCount
		users = append(users, user)
	}

	return users, nil
}

// UsernameExists checks if username is already taken
func (s *UserService) UsernameExists(username string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM users WHERE username = $1`
	err := s.db.QueryRow(query, username).Scan(&count)
	return count > 0, err
}

// EmailExists checks if email is already taken
func (s *UserService) EmailExists(email string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM users WHERE email = $1`
	err := s.db.QueryRow(query, email).Scan(&count)
	return count > 0, err
}

// AdminUpdateUser allows admins to update user details
func (s *UserService) AdminUpdateUser(id string, req *models.AdminUserUpdateRequest) error {
	// Check if user exists and get current username
	userEntity, err := s.GetByID(id)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	user, ok := userEntity.(*models.User)
	if !ok {
		return fmt.Errorf("invalid user entity")
	}

	currentUsername := user.Username

	// If username is being updated, we need to handle the foreign key constraint
	// We'll temporarily disable the constraint by updating in a transaction
	if req.Username != "" && req.Username != currentUsername {
		fmt.Printf("[USER_SERVICE] Updating username from '%s' to '%s' - using transaction\n", currentUsername, req.Username)

		// Start a transaction
		tx, err := s.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to start transaction: %v", err)
		}
		defer tx.Rollback()

		// First, temporarily disable the foreign key constraint
		_, err = tx.Exec("SET session_replication_role = replica;")
		if err != nil {
			fmt.Printf("[USER_SERVICE] Error disabling foreign key constraints: %v\n", err)
			return fmt.Errorf("failed to disable constraints: %v", err)
		}

		// Update the user's username first
		userUpdateQuery := "UPDATE users SET username = $1, updated_at = $2 WHERE id = $3"
		_, err = tx.Exec(userUpdateQuery, req.Username, time.Now(), id)
		if err != nil {
			fmt.Printf("[USER_SERVICE] Error updating user username: %v\n", err)
			return fmt.Errorf("failed to update user username: %v", err)
		}
		fmt.Printf("[USER_SERVICE] Successfully updated user username to '%s'\n", req.Username)

		// Then update all resources that reference the old username
		updateResourcesQuery := "UPDATE resources SET uploader = $1 WHERE uploader = $2"
		result, err := tx.Exec(updateResourcesQuery, req.Username, currentUsername)
		if err != nil {
			fmt.Printf("[USER_SERVICE] Error updating resources uploader field: %v\n", err)
			return fmt.Errorf("failed to update resources for username change: %v", err)
		}
		rowsAffected, _ := result.RowsAffected()
		fmt.Printf("[USER_SERVICE] Successfully updated %d resources with new uploader username\n", rowsAffected)

		// Re-enable foreign key constraints
		_, err = tx.Exec("SET session_replication_role = DEFAULT;")
		if err != nil {
			fmt.Printf("[USER_SERVICE] Error re-enabling foreign key constraints: %v\n", err)
			return fmt.Errorf("failed to re-enable constraints: %v", err)
		}

		// Now handle other fields if they exist
		if req.Email != "" || req.Role != "" {
			updateQuery := "UPDATE users SET updated_at = $1"
			args := []interface{}{time.Now()}
			paramCount := 1

			if req.Email != "" {
				paramCount++
				updateQuery += fmt.Sprintf(", email = $%d", paramCount)
				args = append(args, req.Email)
			}

			if req.Role != "" {
				if err := req.Role.Validate(); err != nil {
					return err
				}
				paramCount++
				updateQuery += fmt.Sprintf(", role = $%d", paramCount)
				args = append(args, req.Role)
			}

			updateQuery += fmt.Sprintf(" WHERE id = $%d", paramCount+1)
			args = append(args, id)

			_, err = tx.Exec(updateQuery, args...)
			if err != nil {
				fmt.Printf("[USER_SERVICE] Error updating additional user fields: %v\n", err)
				return fmt.Errorf("failed to update additional fields: %v", err)
			}
		}

		// Commit the transaction
		err = tx.Commit()
		if err != nil {
			fmt.Printf("[USER_SERVICE] Error committing transaction: %v\n", err)
			return fmt.Errorf("failed to commit transaction: %v", err)
		}

		fmt.Printf("[USER_SERVICE] Username update transaction completed successfully\n")
		return nil
	}

	// If no username change, proceed with normal update
	query := "UPDATE users SET updated_at = $1"
	args := []interface{}{time.Now()}
	paramCount := 1

	if req.Username != "" {
		paramCount++
		query += fmt.Sprintf(", username = $%d", paramCount)
		args = append(args, req.Username)
	}

	if req.Email != "" {
		paramCount++
		query += fmt.Sprintf(", email = $%d", paramCount)
		args = append(args, req.Email)
	}

	if req.Role != "" {
		if err := req.Role.Validate(); err != nil {
			return err
		}
		paramCount++
		query += fmt.Sprintf(", role = $%d", paramCount)
		args = append(args, req.Role)
	}

	query += fmt.Sprintf(" WHERE id = $%d", paramCount+1)
	args = append(args, id)

	fmt.Printf("[USER_SERVICE] Executing normal user update query: %s\n", query)
	_, err = s.db.Exec(query, args...)
	if err != nil {
		fmt.Printf("[USER_SERVICE] Error executing user update: %v\n", err)
		return err
	}

	fmt.Printf("[USER_SERVICE] User update completed successfully\n")
	return nil
}

// ResetUserPassword generates a new temporary password for a user
func (s *UserService) ResetUserPassword(id string) (string, error) {
	// Check if user exists
	_, err := s.GetByID(id)
	if err != nil {
		return "", fmt.Errorf("user not found")
	}

	// Generate a random temporary password
	tempPassword, err := generateTemporaryPassword()
	if err != nil {
		return "", fmt.Errorf("failed to generate temporary password: %v", err)
	}

	// Hash the temporary password
	hashedPassword, err := s.passwordHasher.Hash(tempPassword)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %v", err)
	}

	// Update user's password
	query := `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	_, err = s.db.Exec(query, id, hashedPassword, time.Now())
	if err != nil {
		return "", fmt.Errorf("failed to update password: %v", err)
	}

	return tempPassword, nil
}

// generateTemporaryPassword creates a secure random password
func generateTemporaryPassword() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%"
	const length = 12

	password := make([]byte, length)
	for i := range password {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		password[i] = charset[num.Int64()]
	}

	return string(password), nil
}

// ChangePassword updates a user's password
func (s *UserService) ChangePassword(id string, hashedPassword string) error {
	query := `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	_, err := s.db.Exec(query, id, hashedPassword, time.Now())
	return err
}
