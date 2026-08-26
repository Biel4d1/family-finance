package main

import (
	"context"
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type App struct {
	ctx context.Context
	db  *sql.DB
}

type Transaction struct {
	ID           int     `json:"id"`
	UserName     string  `json:"userName"`
	CategoryName string  `json:"categoryName"`
	Amount       float64 `json:"amount"`
	Description  string  `json:"description"`
	CreatedAt    string  `json:"createdAt"`
}

type UserStat struct {
	Income     float64 `json:"income"`
	Expense    float64 `json:"expense"`
	ExpensePct float64 `json:"expensePct"`
}

type DashboardData struct {
	TotalIncome  float64             `json:"totalIncome"`
	TotalExpense float64             `json:"totalExpense"`
	NetBalance   float64             `json:"netBalance"`
	SavingsRate  float64             `json:"savingsRate"`
	UserStats    map[string]UserStat `json:"userStats"`
	Transactions []Transaction       `json:"transactions"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Update user/password if needed
	connStr := "host=127.0.0.1 user=postgres password=yourpassword dbname=MONEY sslmode=disable"
	var err error
	a.db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
		return
	}
	if err = a.db.Ping(); err != nil {
		log.Printf("Database unreachable: %v", err)
	}
}

func (a *App) GetDashboardData() DashboardData {
	if a.db == nil {
		return DashboardData{}
	}

	rows, err := a.db.Query(`
	SELECT t.id, u.name, c.name, t.amount, COALESCE(t.description, ''), t.created_at::text
	FROM transactions t
	JOIN users u ON t.user_id = u.id
	JOIN categories c ON t.category_id = c.id
	ORDER BY t.created_at DESC
	`)
	if err != nil {
		log.Printf("Query error: %v", err)
		return DashboardData{}
	}
	defer rows.Close()

	var txs []Transaction
	summary := DashboardData{
		UserStats: make(map[string]UserStat),
	}

	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.UserName, &tx.CategoryName, &tx.Amount, &tx.Description, &tx.CreatedAt); err != nil {
			continue
		}
		txs = append(txs, tx)

		stats := summary.UserStats[tx.UserName]
		if tx.Amount > 0 {
			summary.TotalIncome += tx.Amount
			stats.Income += tx.Amount
		} else {
			exp := -tx.Amount
			summary.TotalExpense += exp
			stats.Expense += exp
		}
		summary.UserStats[tx.UserName] = stats
	}

	summary.Transactions = txs
	summary.NetBalance = summary.TotalIncome - summary.TotalExpense
	if summary.TotalIncome > 0 {
		summary.SavingsRate = (summary.NetBalance / summary.TotalIncome) * 100
	}

	for user, stats := range summary.UserStats {
		if summary.TotalExpense > 0 {
			stats.ExpensePct = (stats.Expense / summary.TotalExpense) * 100
		}
		summary.UserStats[user] = stats
	}

	return summary
}

func (a *App) AddTransaction(user string, txType string, amount float64, categoryID int, description string) bool {
	if txType == "expense" {
		amount = -amount
	}
	var userID int
	err := a.db.QueryRow("SELECT id FROM users WHERE name = $1", user).Scan(&userID)
	if err != nil {
		return false
	}

	_, err = a.db.Exec(`
	INSERT INTO transactions (user_id, category_id, amount, description)
	VALUES ($1, $2, $3, $4)`,
			   userID, categoryID, amount, description,
	)
	return err == nil
}
