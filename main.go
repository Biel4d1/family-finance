package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	_ "github.com/lib/pq"
)

var db *sql.DB

type Transaction struct {
	ID           int
	UserName     string
	CategoryName string
	Amount       float64
	Description  string
	CreatedAt    string
}

type UserStat struct {
	Income     float64
	Expense    float64
	ExpensePct float64
}

type DashboardData struct {
	TotalIncome  float64
	TotalExpense float64
	NetBalance   float64
	SavingsRate  float64
	UserStats    map[string]UserStat
	Transactions []Transaction
}

func initDB() {
	connStr := "host=127.0.0.1 user=postgres password=12345 dbname=MONEY sslmode=disable"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Database unreachable:", err)
	}
	fmt.Println("Connected to PostgreSQL successfully!")
}

func getDashboardData() (DashboardData, error) {
	rows, err := db.Query(`
		SELECT t.id, u.name, c.name, t.amount, COALESCE(t.description, ''), t.created_at::text
		FROM transactions t
		JOIN users u ON t.user_id = u.id
		JOIN categories c ON t.category_id = c.id
		ORDER BY t.created_at DESC
	`)
	if err != nil {
		return DashboardData{}, err
	}
	defer rows.Close()

	var txs []Transaction
	summary := DashboardData{
		UserStats: make(map[string]UserStat),
	}

	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.UserName, &tx.CategoryName, &tx.Amount, &tx.Description, &tx.CreatedAt); err != nil {
			return DashboardData{}, err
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

	return summary, nil
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	data, err := getDashboardData()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, data)
}

func handleAddTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	user := r.FormValue("user")
	txType := r.FormValue("type")
	amountRaw, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	categoryID := r.FormValue("category")
	description := r.FormValue("description")

	amount := amountRaw
	if txType == "expense" {
		amount = -amountRaw
	}

	var userID int
	err := db.QueryRow("SELECT id FROM users WHERE name = $1", user).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid user", http.StatusBadRequest)
		return
	}

	_, err = db.Exec(`
		INSERT INTO transactions (user_id, category_id, amount, description) 
		VALUES ($1, $2, $3, $4)`,
		userID, categoryID, amount, description,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	initDB()
	defer db.Close()

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/add", handleAddTransaction)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
