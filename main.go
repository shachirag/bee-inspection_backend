package main

import "bee_inspection/app"

// @title Bee Inspection
// @version 0.0.1
// @description Bee Inspection Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host pjmmmqhec2.ap-south-1.awsapprunner.com
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}
