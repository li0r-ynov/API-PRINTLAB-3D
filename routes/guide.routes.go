package routes

import(
	"net/http"
	"printlab/controllers"
)

func GuideRoutes(mux *http.ServeMux){
	mux.HandleFunc("GET/guide", controllers.Guide)
}