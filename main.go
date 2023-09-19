package main

import (
	"fmt"
	"forum/config"
	"forum/controllers"
	"forum/routes"
	"net/http"
	"os"
	// "github.com/mattn/go-sqlite3"
)

func init() {
	fmt.Println("from init")
	var err error

	controllers.DB, err = config.GetDB()
	if err != nil {
		fmt.Println("connection database Error")
		os.Exit(0)
	}
	req:=`
	CREATE TABLE IF NOT EXISTS Session (
		id                   integer  not null,
		 sessionId varchar(250) ,
		 email		varchar(250),
		 datefin		TIMESTAMP,
		 constraint PK_SESS primary key (id)
	 );
	`
	_,erree:=controllers.DB.Exec(req)
	if erree!=nil{
		fmt.Println("Erreur lors de la creation de la table session")
		os.Exit(0)
	}
	
}

var PORT = ":8080"

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	routes.Route()
	fmt.Println("Listening in http://localhost" + PORT)

	http.ListenAndServe(PORT, nil)
	
	defer controllers.DB.Close()

	

}
