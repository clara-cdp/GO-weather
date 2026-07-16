package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

func (myApp *Config) getClimaText() (*canvas.Text, *canvas.Text, *canvas.Text, *canvas.Text) { //canvas * property: rain, minTemp, maxTemp, hum

	var forecast Daily
	var precipitation, maxTemp, minTemp, humidity *canvas.Text

	weatherForecast, err := forecast.ObtainInfo()
	//fmt.Println(weatherForecast)
	if err != nil {

		gray := color.NRGBA{R: 155, G: 155, B: 155, A: 255}
		precipitation = canvas.NewText("Precipitation Probability: Undefined", gray)
		maxTemp = canvas.NewText("Temp. Max: Undefined", gray)
		minTemp = canvas.NewText("Temp. Min: Undefined", gray)
		humidity = canvas.NewText("Humidity: Undefined", gray)

	} else {
		hue := color.NRGBA{R: 0, G: 180, B: 0, A: 255}
		if weatherForecast.PrecipitationProbability < 50 {
			hue = color.NRGBA{R: 180, G: 0, B: 0, A: 255}
		}
		precipitationText := fmt.Sprintf("Precipitation Probability :%d%%", weatherForecast.PrecipitationProbability)
		maxTempText := fmt.Sprintf("Max. Temperature: %d", weatherForecast.MaxTemperature)
		tempMinTxt := fmt.Sprintf("Min. Temperature: %d", weatherForecast.MinTemperature)
		humidityText := fmt.Sprintf("Humidity: %d%%", weatherForecast.RelHumidity)

		precipitation = canvas.NewText(precipitationText, hue)
		maxTemp = canvas.NewText(maxTempText, nil)
		minTemp = canvas.NewText(tempMinTxt, nil)
		humidity = canvas.NewText(humidityText, hue)
	}
	precipitation.Alignment = fyne.TextAlignLeading
	maxTemp.Alignment = fyne.TextAlignCenter
	minTemp.Alignment = fyne.TextAlignCenter
	humidity.Alignment = fyne.TextAlignTrailing

	return precipitation, maxTemp, minTemp, humidity

}
