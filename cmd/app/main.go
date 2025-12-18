package main

import (
	"database/sql"
	"log"
	_ "github.com/mattn/go-sqlite3"
	"example/solid/internel/orders"
)

func main() {
	db, err := sql.Open("sqlite3", "orderdb")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := orders.NewSQLiteRepo(db)
	if err := repo.Init(); err != nil {
		log.Fatal(err)
	}

	//email
	emailSvc := orders.NewOrderServis(repo, orders.EmailSender{})
	if err := emailSvc.CreateOrder("Иван", []string{"яблоко", "банан"}, 10.5); err != nil {
		log.Fatal(err)
	}

	//sms
	smsSvc := orders.NewOrderServis(repo, orders.SMSSender{})
	if err := smsSvc.CreateOrder("Мария", []string{"хлеб"}, 2.2); err != nil {
		log.Fatal(err)
	}
}
