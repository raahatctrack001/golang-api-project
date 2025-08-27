package handlers

import (
	"fmt"
	"net/http"
)

type User struct {
	Name string `json:"name"`
	Role string  `json:"role"`
	Age  int `json:"age"`
	}
func GetStudentsHandler(w http.ResponseWriter, r *http.Request) {
	//read body data
	queryParams := r.URL.Query()
	params := make(map[string]interface{});

	for key, values := range queryParams {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	fmt.Printf("Query Params: %v\n", queryParams)
	name := params["name"]
	fmt.Println("name", name)

	
}

func LoginHandler(w *http.ResponseWriter, r *http.Request){
	
}