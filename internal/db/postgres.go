package db
import(
	"database/sql"
	"log"
	_ "github.com/lib/pq"
)

func ConnectDatabase(dbURL string) *sql.DB{
	db, err:=sql.Open("postgres",dbURL)
	if err!=nil{
		log.Fatal("DB Connection error:",err)
	}

	if err:= db.Ping();err!=nil{
		log.Fatal("DB ping failed:",err)
	}

	log.Println("connected to Postgresql database")
	return db
}

