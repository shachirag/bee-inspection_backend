package main

import "tbvAssistant/app"

// @title TBV Assistant
// @version 0.0.1
// @description TBV Assistant Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host tc5hjpqmtm.us-east-1.awsapprunner.com
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}
