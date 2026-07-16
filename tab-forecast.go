package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// graphic location container function

func (myApp *Config) forecastTab() *fyne.Container {
	graphic := myApp.obtainingGraphics()
	graphicContainer := container.NewVBox(graphic)
	myApp.ClimateGraphic = graphicContainer

	return graphicContainer
}

// obtaining graphic conatiner
func (myApp *Config) obtainingGraphics() *canvas.Image {
	url := "https://my.meteoblue.com/visimage/meteogram_web_hd?look=KILOMETER_PER_HOUR%2CCELSIUS%2CMILLIMETER&apikey=5838a18e295d&temperature=C&windspeed=kmh&precipitationamount=mm&winddirection=3char&city=Abrera&iso2=es&lat=41.5168&lon=1.901&asl=111&tz=Europe%2FMadrid&lang=es&sig=b353aab637f77ab97ae54cbd760554f2"
	err := myApp.downloadFiles(url, "pronostic.png")
	var img *canvas.Image

	if err != nil {
		img = canvas.NewImageFromResource(resourceNodisponiblePng) //from bundle.go
	} else {
		img = canvas.NewImageFromFile("pronostic.png")
	}
	img.SetMinSize(fyne.Size{
		Width:  770,
		Height: 480,
	})
	img.FillMode = canvas.ImageFillOriginal
	return img
}

// remote images download
func (myApp *Config) downloadFiles(url string, fileName string) error {
	response, err := myApp.HTTPClient.Get(url)
	if err != nil {
		return err
	}
	if response.StatusCode != 200 {
		return errors.New("wrong code received")
	}

	binary, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	img, _, err := image.Decode(bytes.NewReader(binary))
	if err != nil {
		return err
	}

	//Obtaining output
	file, err := os.Create(fmt.Sprintf("./%s" + fileName))
	if err != nil {
		return err
	}

	//COde
	err = png.Encode(file, img)
	if err != nil {
		return err
	}
	return nil

}
