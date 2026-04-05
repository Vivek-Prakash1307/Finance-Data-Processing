package db

import(
	"database/sql"
	"log"
)

func RunMigrations(db *sql.DB){
	createUserTable(db)
	createSessionTable(db)
	createFinancialTable(db)
}

func createUserTable(db *sql.DB){
	query :=`
	CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	email VARCHAR(100) UNIQUE NOT NULL,
	password TEXT NOT NULL,
	role VARCHAR(20) CHECK(role IN ('viewer','analyst','admin')) NOT NULL,
	status VARCHAR(20) DEFAULT 'active',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

	);`

	_,err:=db.Exec(query)
	if err!=nil{
		log.Fatal("Error creating users table:",err)
	}
}

func createSessionTable(db *sql.DB){
	query:=`
	CREATE TABLE IF NOT EXISTS user_sessions(
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id) ON DELETE CASCADE,
		token TEXT NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_,err:=db.Exec(query)
	if err!=nil{
		log.Fatal("Error creating sessions table:",err)
	}
}

func createFinancialTable(db *sql.DB){
	query:=`
	CREATE TABLE IF NOT EXISTS financial_records(
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id) ON DELETE CASCADE,
		amount NUMERIC(12,2) NOT NULL,
		type VARCHAR(10) CHECK(type IN('income','expenses')) NOT NULL,
		category VARCHAR (50) NOT NULL,
		record_date DATE NOT NULL,
		notes TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_,err:=db.Exec(query)
	if err!=nil{
		log.Fatal("Error creating financial_records table:",err)
	}
}

