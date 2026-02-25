package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

type Config struct {
	App      fyne.App    //Definim que emprara Fyne per construir la GUI de l'App
	InfoLog  *log.Logger //Definim un Log d'accions
	ErrorLog *log.Logger //Definim un Log d'errors
}

func main() {

	myApp := app.New()                  // creating "canvas"
	window := myApp.NewWindow("My App") // create a window in the canvas (tab)

	window.SetContent(widget.NewLabel("Henlow!"))
	window.ShowAndRun() //temp pre-compilation

}
