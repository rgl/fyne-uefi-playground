package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	xEmbedded "fyne.io/x/fyne/driver/embedded"
)

// see https://github.com/usbarmory/go-boot/tree/main/uefi#building-applications
// see https://github.com/andydotxyz/fyne-x/tree/feature/embedded
// see https://github.com/fyne-io/fyne-x/pull/110
func main() {
	a := app.New()
	d := xEmbedded.NewUEFIDriver()
	app.SetDriverDetails(a, d)
	w := a.NewWindow("Hello World")

	w.SetContent(widget.NewLabel("Hello World!"))
	w.ShowAndRun()
}
