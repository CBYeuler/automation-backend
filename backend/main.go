package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CBYeuler/automation-backend/backend/database"
	"github.com/CBYeuler/automation-backend/backend/handler"
	"github.com/CBYeuler/automation-backend/backend/repository"
	"github.com/CBYeuler/automation-backend/backend/service"
	"github.com/CBYeuler/automation-backend/backend/simulation"
	"github.com/gin-gonic/gin"
)

func main() {
	path := flag.String("db", "../data/automation.db", "SQLite database path")
	action := flag.String("migrate", "", "run up, down (one step), or version and exit")
	flag.Parse()
	if err := run(*path, *action); err != nil {
		log.Fatal(err)
	}
}

func run(path, action string) (err error) {
	db, err := database.Open(path)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, pool.Close()) }()
	command := action
	if command == "" {
		command = "up"
	}
	version, dirty, err := database.Migrate(db, command)
	if err != nil {
		return fmt.Errorf("Migration %s failed (version=%d dirty=%t): %v", command, version, dirty, err)
	}
	log.Printf("Schema version=%d dirty=%t", version, dirty)
	if action != "" {
		return nil
	}

	machineRepo := repository.NewMachineRepository(db)
	machineService := service.NewMachineService(machineRepo)
	machineHandler := handler.NewMachineHandler(machineService)

	machineSimulator := simulation.NewMachineSimulator(machineRepo)
	router := gin.Default()

	// Define a simple health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
		})
	})
	api := router.Group("/api/v1")
	{

		api.POST("/machines", machineHandler.CreateMachine)
		api.GET("/machines", machineHandler.GetMachines)
		api.GET("/machines/:id", machineHandler.GetMachineByID)
		api.PUT("/machines/:id", machineHandler.UpdateMachine)
		api.DELETE("/machines/:id", machineHandler.DeleteMachine)

	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		return err
	}
	log.Println("Starting API server on :8080")
	return serve(ctx, listener, router, machineSimulator, 10*time.Second)
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, sim *simulation.MachineSimulator, timeout time.Duration) error {
	workers, cancel := context.WithCancel(ctx)
	done := sim.StartGlobalSimulation(workers)
	defer func() { cancel(); <-done }()

	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	result := make(chan error, 1)
	go func() { result <- server.Serve(listener) }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
	}
	log.Println("Stopping simulator and draining HTTP requests")
	drain, stop := context.WithTimeout(context.Background(), timeout)
	defer stop()
	err := server.Shutdown(drain)
	if err != nil {
		err = errors.Join(err, server.Close())
	}
	if serveErr := <-result; !errors.Is(serveErr, http.ErrServerClosed) {
		return errors.Join(err, serveErr)
	}
	return err
}
