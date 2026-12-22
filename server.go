package main


import (
	"fiber_frame_work_tuto2/src"
	"log"
)

func main() {
	app := src.SetupApp()
	port := ":4000"
	log.Println("Server is running on http://localhost", port)
	app.Listen(port)
}

