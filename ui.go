package main

import (
	"fyne.io/fyne/v2/container"
	_ "golang.org/x/sys/windows"
)

func (app *Config) makeUI() {
	precipitation, maxTemp, minTemp, humidity := app.getClimaText()

	dataContainer := container.NewGridWithColumns(
		4,
		precipitation,
		maxTemp,
		minTemp,
		humidity,
	)

	app.DataContainer = dataContainer

	toolbar := app.getToolBar(app.MainWindow)

	finalContainer := container.NewVBox(dataContainer, toolbar, tabs)
	app.MainWindow.SetContent(finalContainer)

}
