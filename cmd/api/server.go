package main

import (
	"crypto/tls"
	"fmt"

	// mw "golang/internal/api/middlewares"
	"golang/internal/api/routers"
	// utils "golang/pkg/utils"
	"golang/internal/repositories/mysql"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)


func main() {
	// *****************start database connection*****************
	_, err := mysql.ConnectMySQL()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer mysql.DB.Close()

	row := mysql.DB.QueryRow("SELECT VERSION()")

	var version string
	err = row.Scan(&version)
	if err != nil {
		log.Fatalf("Error fetching version: %v", err)
	}
	fmt.Println("MySQL Version:", version)

	// *****************end database connection*****************

	// *****************start server*****************
	port := 8080
	mux := http.NewServeMux()
	
	cert := "../../cert.pem"
	key := "../../key.pem"
	
	// TLS configuration
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	
	// Set up routes and middlewares
	router := routers.MainRouter()
	mux.Handle("/", router);
	
	// rateLimiter := mw.NewRateLimiter(100, 1) // 100 requests per minute
	// HPPOptions := mw.HPPOptions{
	// 	CheckQuery:                  true,
	// 	CheckBody:                   true,
	// 	CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
	// 	Whitelist:                   []string{"sortBy", "sortOrder", "limit", "page"},
	// }
	// Apply middlewares
	// secureMux := utils.ApplyMiddlewares(router, mw.SecurityHeaders, mw.Compression, mw.Hpp(HPPOptions), mw.ResponseTimeMiddleware)

	//custom server with TLS
	server := &http.Server{
		Addr: fmt.Sprintf(":%d", port),	
		Handler: mux,
		TLSConfig: tlsConfig,
	}

	// Start server
	fmt.Printf("Server is running on port %d\n", port)
	err = server.ListenAndServeTLS(cert, key);
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
	// *****************end server*****************
}	
