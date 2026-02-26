package main

import (
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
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

	//tabs menu
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("forecast", theme.HomeIcon(), canvas.NewText("hellow from the other side", nil)),
		container.NewTabItemWithIcon("aemet forecast", theme.InfoIcon(), canvas.NewText("la la land", nil)),
	)
	finalContainer := container.NewVBox(dataContainer, toolbar, tabs)
	app.MainWindow.SetContent(finalContainer)

}
