package main

import (
	"database/sql"
	"go-weather/repository"
	"log"
	"net/http"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	_ "fyne.io/fyne/v2/widget"
	_ "github.com/glebarez/go-sqlite"
)

type Config struct {
	App            fyne.App    // GUI
	InfoLog        *log.Logger // Action log
	ErrorLog       *log.Logger // Error log
	MainWindow     fyne.Window
	DataContainer  *fyne.Container
	HTTPClient     http.Client // save url request
	ClimateGraphic *fyne.Container
	DB             repository.Repository // db connection pointer
	RecordsTable   *widget.Table
	Records        [][]interface{}
}

var myApp Config

func main() {

	// creating a fyne app
	fyneApp := app.NewWithID("CiberArts.ecoVeggieApp")
	myApp.App = fyneApp

	//creating app logs
	myApp.InfoLog = log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)        // info logs
	myApp.ErrorLog = log.New(os.Stdout, "ERROR\t", log.Ldate|log.Lshortfile) // error logs

	//data connection
	sqlDB, err := myApp.connectDB()
	if err != nil {
		log.Panic(err)
	}
	//data repo
	myApp.setupDB(sqlDB)

	//create and define fyne window
	myApp.MainWindow = fyneApp.NewWindow("Eco Veggie Patch")
	myApp.MainWindow.Resize(fyne.NewSize(800, 500)) // window width
	myApp.MainWindow.SetFixedSize(true)
	myApp.MainWindow.SetMaster()

	myApp.makeUI() // graphic interface with content

	//show and tell(execute, really)
	myApp.MainWindow.ShowAndRun()
}

func (myApp *Config) connectDB() (*sql.DB, error) { //find an store enviroment variables
	path := ""

	if os.Getenv("DB_PATH") != "" {
		path = os.Getenv("DB_PATH")
	} else {
		path = myApp.App.Storage().RootURI().Path() + "/sql.db"
		myApp.InfoLog.Println("the db is in : ", path)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (myApp *Config) setupDB(sqlDB *sql.DB) {
	myApp.DB = repository.NewSQLiteRepository(sqlDB)

	err := myApp.DB.Migrate()
	if err != nil {
		myApp.ErrorLog.Println(err)
		log.Panic()
	}
}
