package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB
var tmpl *template.Template

type User struct {
	ID    int
	Name  string
	Money int
}

type PageData struct {
	Users        []User
	IDIconURL    string
	NameIconURL  string
	MoneyIconURL string
	Message      string
	MessageType  string
}

func main() {
	var err error
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbName := os.Getenv("DB_NAME")
	instanceConnectionName := os.Getenv("INSTANCE_CONNECTION_NAME")

	if dbUser == "" || dbPass == "" || dbName == "" || instanceConnectionName == "" {
		log.Fatal("DB_USER, DB_PASS, DB_NAME, INSTANCE_CONNECTION_NAME の環境変数を設定してください")
	}

	dsn := fmt.Sprintf(
		"%s:%s@unix(/cloudsql/%s)/%s?parseTime=true",
		dbUser,
		dbPass,
		instanceConnectionName,
		dbName,
	)

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("データベースに接続できませんでした: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("データベースへのPingに失敗しました: %v", err)
	}
	log.Println("データベースへの接続に成功しました")

	tmpl, err = template.ParseFiles("templates/index.html")

	if err != nil {
		log.Fatalf("HTMLテンプレートのパースに失敗しました: %v", err)
	}

	http.HandleFunc("/", viewHandler)
	http.HandleFunc("/add", addUserHandler)
	http.HandleFunc("/update", updateMoneyHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")
	messageType := r.URL.Query().Get("type")

	rows, err := db.Query("SELECT id, name, money FROM users ORDER BY id")
	if err != nil {
		log.Printf("ユーザーデータ取得エラー: %v", err)
		http.Error(w, fmt.Sprintf("ユーザーデータ取得エラー: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Money); err != nil {
			log.Printf("ユーザーデータのスキャンエラー: %v", err)
			http.Error(w, fmt.Sprintf("ユーザーデータのスキャンエラー: %v", err), http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	data := PageData{
		Users: users,
		IDIconURL:    "https://storage.cloud.google.com/myapp-images-nome/image_id.png",
		NameIconURL:  "https://storage.cloud.google.com/myapp-images-nome/image_name.png",
		MoneyIconURL: "https://storage.cloud.google.com/myapp-images-nome/image_money.png",
		Message:      message,
		MessageType:  messageType,
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("テンプレートのレンダリングエラー: %v", err)
		http.Error(w, fmt.Sprintf("HTMLテンプレートのレンダリングエラー: %v", err), http.StatusInternalServerError)
	}
}

func addUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusMethodNotAllowed)
		return
	}

	name := r.FormValue("name")
	moneyStr := r.FormValue("money")

	money, err := strconv.Atoi(moneyStr)
	if err != nil {
		log.Printf("資金の変換エラー: %v", err)
		http.Redirect(w, r, "/?message=資金は数値で入力してください&type=error", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("INSERT INTO users (name, money) VALUES (?, ?)", name, money)
	if err != nil {
		log.Printf("ユーザー登録エラー: %v", err)
		http.Redirect(w, r, "/?message=ユーザー登録に失敗しました&type=error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/?message=ユーザーを登録しました！&type=success", http.StatusFound)
}

func updateMoneyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.FormValue("id")
	amountStr := r.FormValue("amount")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/?message=無効なIDです&type=error", http.StatusBadRequest)
		return
	}

	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		http.Redirect(w, r, "/?message=無効な金額です&type=error", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE users SET money = money + ? WHERE id = ?", amount, id)
	if err != nil {
		log.Printf("資金更新エラー: %v", err)
		http.Redirect(w, r, "/?message=資金の更新に失敗しました&type=error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}