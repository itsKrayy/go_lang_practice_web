package routes

import (
	"fmt"
	"net/http"

	"github.com/itsKrayy/go_practice_web/controllers"
)

func HelloWorld() {
	fmt.Println("Hello from routes")
}

func SetRoutes(http *http.ServeMux) {
	http.HandleFunc("/", controllers.Greetings)
	http.HandleFunc("/user", controllers.DataRet)
	http.HandleFunc("/submit", controllers.SubmitRTUData)
	http.HandleFunc("/api/get-server-time", controllers.GetServerTime)
	http.HandleFunc("/api/get-config", controllers.GetJSON)
	http.HandleFunc("/api/send-config", controllers.PostHandler)
}
