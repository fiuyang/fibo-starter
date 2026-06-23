package main

import "fibo/server"

// @title Go-Starter
// @version 1.0
// @description Go-Starter
// @host localhost:8000
// @BasePath /api/v1

// @securityDefinitions.apikey	Bearer
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
// @Security
func main() {
	app := server.InitApp()
	defer server.Cleanup(app)

	go server.StartServer(app)

	server.WaitForShutdown(app)
}
