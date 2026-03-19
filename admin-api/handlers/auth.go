package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/notification-system/shared/models"
)

// AuthLogin POST /admin/v1/auth/login
func (h *Handler) AuthLogin(c *fiber.Ctx) error {
	var req models.AuthLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	var user models.DashboardUser
	err := h.db.QueryRow(c.Context(), `SELECT id, email, password_hash, first_name, last_name, role, account_id, created_at FROM dashboard_users WHERE email = $1`, req.Email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.Role, &user.AccountID, &user.CreatedAt)
	if err != nil {
		return c.Status(401).JSON(models.ErrorResponse{Error: "invalid credentials", Code: 401})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return c.Status(401).JSON(models.ErrorResponse{Error: "invalid credentials", Code: 401})
	}

	// Generate JWT
	secret := h.cfg.JWT.Secret
	if secret == "" {
		secret = "default_dev_secret" // fallback for development
	}

	claims := jwt.MapClaims{
		"sub":        user.ID,
		"email":      user.Email,
		"role":       user.Role,
		"account_id": user.AccountID,
		"exp":        time.Now().Add(time.Hour * 24).Unix(), // 1 day
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to generate token", Code: 500})
	}

	return c.JSON(models.AuthResponse{
		Token: t,
		User:  user,
	})
}

// AuthSignup POST /admin/v1/auth/signup
// Only allows creating CLIENT users with their own tenant Account
func (h *Handler) AuthSignup(c *fiber.Ctx) error {
	var req models.AuthSignupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	// 1. Check if user exists
	var exists bool
	h.db.QueryRow(c.Context(), `SELECT EXISTS(SELECT 1 FROM dashboard_users WHERE email = $1)`, req.Email).Scan(&exists)
	if exists {
		return c.Status(400).JSON(models.ErrorResponse{Error: "email already in use", Code: 400})
	}

	// 2. Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to hash password", Code: 500})
	}

	// 3. Create Tenant Account
	accountID := uuid.New().String()
	_, err = h.db.Exec(c.Context(),
		`INSERT INTO accounts (id, name, email, plan, status, quota_per_day) VALUES ($1, $2, $3, 'free', 'active', 1000)`,
		accountID, req.CompanyName, req.Email,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to create account", Code: 500})
	}

	// 4. Create DashboardUser
	userID := uuid.New().String()
	_, err = h.db.Exec(c.Context(),
		`INSERT INTO dashboard_users (id, email, password_hash, first_name, last_name, role, account_id) VALUES ($1, $2, $3, $4, $5, 'CLIENT', $6)`,
		userID, req.Email, string(hash), req.FirstName, req.LastName, accountID,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to create user", Code: 500})
	}

	// Automatically log them in
	var user models.DashboardUser
	user.ID = userID
	user.Email = req.Email
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Role = "CLIENT"
	user.AccountID = &accountID
	user.CreatedAt = time.Now()

	secret := h.cfg.JWT.Secret
	if secret == "" {
		secret = "default_dev_secret"
	}
	claims := jwt.MapClaims{
		"sub":        user.ID,
		"email":      user.Email,
		"role":       user.Role,
		"account_id": user.AccountID,
		"exp":        time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, _ := token.SignedString([]byte(secret))

	return c.Status(201).JSON(models.AuthResponse{
		Token: t,
		User:  user,
	})
}

// ListUsers GET /admin/v1/users (Admin or Tenant)
func (h *Handler) ListUsers(c *fiber.Ctx) error {
	role := c.Locals("role")
	accountID := c.Locals("account_id")

	query := `SELECT id, email, first_name, last_name, role, account_id, created_at FROM dashboard_users`
	var args []interface{}

	if role != "ADMIN" {
		query += ` WHERE account_id = $1`
		args = append(args, accountID)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	var users []models.DashboardUser
	for rows.Next() {
		var u models.DashboardUser
		rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Role, &u.AccountID, &u.CreatedAt)
		users = append(users, u)
	}
	if users == nil {
		users = []models.DashboardUser{}
	}
	return c.JSON(users)
}

// UpdateUser PUT /admin/v1/users/:id
func (h *Handler) UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	role := c.Locals("role")
	accountID := c.Locals("account_id")

	if role != "ADMIN" {
		var userAccountID string
		err := h.db.QueryRow(c.Context(), `SELECT account_id FROM dashboard_users WHERE id = $1`, id).Scan(&userAccountID)
		if err != nil {
			return c.Status(404).JSON(models.ErrorResponse{Error: "user not found", Code: 404})
		}
		if accountID == nil || accountID.(string) != userAccountID {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Role      string `json:"role"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	// Non-admin cannot change role to ADMIN
	if role != "ADMIN" && req.Role == "ADMIN" {
		req.Role = "CLIENT"
	}

	_, err := h.db.Exec(c.Context(),
		`UPDATE dashboard_users SET first_name = $1, last_name = $2, role = $3, updated_at = NOW() WHERE id = $4`,
		req.FirstName, req.LastName, req.Role, id,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}

	return c.JSON(fiber.Map{"message": "updated"})
}

// DeleteUser DELETE /admin/v1/users/:id
func (h *Handler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	role := c.Locals("role")
	accountID := c.Locals("account_id")

	if role != "ADMIN" {
		var userAccountID string
		err := h.db.QueryRow(c.Context(), `SELECT account_id FROM dashboard_users WHERE id = $1`, id).Scan(&userAccountID)
		if err != nil {
			return c.Status(404).JSON(models.ErrorResponse{Error: "user not found", Code: 404})
		}
		if accountID == nil || accountID.(string) != userAccountID {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
	}

	_, err := h.db.Exec(c.Context(), `DELETE FROM dashboard_users WHERE id = $1`, id)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}

	return c.SendStatus(204)
}
