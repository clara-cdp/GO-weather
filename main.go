package main

import (
	"log"
	"net/http"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	_ "fyne.io/fyne/v2/widget"
)

type Config struct {
	App            fyne.App    // GUI
	InfoLog        *log.Logger // Action log
	ErrorLog       *log.Logger // Error log
	MainWindow     fyne.Window
	DataContainer  *fyne.Container
	HTTPClient     http.Client // save url request
	ClimateGraphic *fyne.Container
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

	//data repo

	//create and define fyne window
	myApp.MainWindow = fyneApp.NewWindow("Eco Veggie Patch")
	myApp.MainWindow.Resize(fyne.NewSize(800, 500)) // window width
	myApp.MainWindow.SetFixedSize(true)
	myApp.MainWindow.SetMaster()

	myApp.makeUI() // graphic interface with content

	//show and tell(execute, really)
	myApp.MainWindow.ShowAndRun()
}
