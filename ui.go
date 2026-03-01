package main

import (
	"time"

	"fyne.io/fyne/v2"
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

	/*----------------------------------------------*/

	contentTabOne := app.forecastTab()
	//tabs menu
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("forecast", theme.HomeIcon(), contentTabOne),
		container.NewTabItemWithIcon("aemet forecast", theme.InfoIcon(), canvas.NewText("la la land", nil)),
	)

	//tabs
	tabs.SetTabLocation(container.TabLocationTop)

	/*------------------------------------------------*/
	finalContainer := container.NewVBox(dataContainer, toolbar, tabs)
	app.MainWindow.SetContent(finalContainer)

	go func() {
		for range time.Tick(time.Second * 30) {
			fyne.Do(func() {
				myApp.updateClimateData()
			})
		}
	}()
}

func (myApp *Config) updateClimateData() {
	myApp.InfoLog.Println("updating data")
	precipitation, maxTemp, minTemp, humidity := myApp.getClimaText()
	myApp.ClimateGraphic.Objects = []fyne.CanvasObject{precipitation, maxTemp, minTemp, humidity}
	myApp.ClimateGraphic.Refresh()

	graphic := myApp.obtainingGraphics()
	myApp.ClimateGraphic.Objects = []fyne.CanvasObject{graphic}
	myApp.ClimateGraphic.Refresh()

}

/*
func (myApp *Config) refreshRecordsTable() {
	myApp.Records = myApp.getRecordsTab()
	myApp.RecordsTable.Refresh()

}*/
