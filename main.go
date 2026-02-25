package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)


func main() {

	myApp := app.New()                  // creating "canvas"
	window := myApp.NewWindow("My App") // create a window in the canvas (tab)

	window.SetContent(widget.NewLabel("Henlow!"))
	window.ShowAndRun() //temp pre-compilation




	//---- 

	


}
