package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// we need
// server : to enable http service,
// 	- http server : [✅]
//  - https server :
//  - grpc server
// handlers : to map the logical execution for a given request
// routes : that map "api-paths" to handlers
// router : that uses the routes nad handlers and do the needful for each request : [✅]
// middlewares :
// - req loggin middlewares
// - response loggin middlewares
// - validation of req middlewares
// - caching middleware for ease of handling responses
// - api rate limiting and throttling middlewares

type CustomHTTPServer struct {
	Port            int
	ReadTimeOutSec  int
	WriteTimeOutSec int
	MaxHeaderBytes  int
	Router          *gin.Engine
}

// Middlewares
// basically, you are writing a function, who is given a request like any handler
// this handler-func, act on the request.
// so middlewares return func func
func addRequestTimeout(timeout time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		fmt.Println("inside middleware : ", time.Now().UnixMilli())
		// Create a new context with a timeout
		timeoutCtx, cancel := context.WithTimeout(ctx.Request.Context(), timeout)
		defer cancel() // Important: ensures resources are cleaned up

		// Replace the original request context with the new one
		ctx.Request = ctx.Request.WithContext(timeoutCtx)
		fmt.Println("before ping handler : ", time.Now().UnixMilli())
		// Call the next handler in the chain
		ctx.Next()
		fmt.Println("After ping handler : ", time.Now().UnixMilli())
		// After the handler returns, check if the timeout was exceeded.
		if timeoutCtx.Err() == context.DeadlineExceeded {
			fmt.Println("timeout error : ", time.Now().UnixMilli())
			log.Println("Request timed out")
			// If the response hasn't been written yet, send a timeout error
			if !ctx.Writer.Written() {
				ctx.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{"error": "request timed out"})
			}
		}
	}
}

// Handlers
func pingHandler(ctx *gin.Context) {
	// time.Sleep(time.Second * 10)
	// First, check if the context has already been cancelled.
	// This is a good practice to avoid starting work if the deadline has already passed.
	// if ctx.Request.Context().Err() != nil {
	// 	fmt.Println("pingHandler: request already cancelled, not starting work.")
	// 	return // The middleware will handle sending the timeout response.
	// }
	fmt.Println("pingHandler: work started.")

	// // If not cancelled, start the long-running task that can be cancelled.
	// select {
	// case <-time.After(10 * time.Second):
	// 	// This case is selected if the 6-second "work" completes without cancellation.
	// 	fmt.Println("pingHandler: work finished, sending response.")
	// 	ctx.JSON(http.StatusOK, "pong")
	// case <-ctx.Request.Context().Done():
	// 	// This case is selected if the context is cancelled *during* the 6-second wait.
	// 	fmt.Println("pingHandler: request cancelled, stopping work.")
	// }
	// Simulate a task with 10 steps, each taking 1 second.
	for i := 1; i <= 10; i++ {
		// Before starting a step, check if the context has been cancelled.
		select {
		case <-ctx.Request.Context().Done():
			// The context's deadline was exceeded or it was cancelled.
			// Log that we are stopping and return. The middleware will handle the response.
			fmt.Printf("pingHandler: Step %d: request cancelled, stopping work.\n", i)
			return
		default:
			// Context is still active, proceed with the next step.
		}

		fmt.Printf("pingHandler: Starting step %d...\n", i)
		time.Sleep(1 * time.Second)
		fmt.Printf("pingHandler: Finished step %d.\n", i)
	}

	fmt.Println("pingHandler: All steps completed successfully.")
	ctx.JSON(http.StatusOK, gin.H{"message": "pong"})
}

func addSystemHandler(router *gin.Engine) {
	router.GET("/ping", addRequestTimeout(time.Second * 5), pingHandler)
}

func addMetricsHandler(router *gin.Engine) {
	// TODO
}

func addUserAPIs(router *gin.RouterGroup) {
	// todo
	router.POST("/create", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "user created successfully"})
	})
}

func addLibraryAPIs(router *gin.RouterGroup) {
	// todo
}

func addAdminAPIs(router *gin.RouterGroup) {
	// todo
}

func addServicesHandler(router *gin.Engine) {
	// user apis
	userGroup := router.Group("/user")
	addUserAPIs(userGroup)

	// library booknig
	libraryGroup := router.Group("/library")
	addLibraryAPIs(libraryGroup)
	// admin APIS
	libAdminGroup := router.Group("/admin")
	addAdminAPIs(libAdminGroup)
}

func configureRouter(router *gin.Engine) {
	// // Add the timeout middleware to all routes
		// router.Use(addRequestTimeout(5 * time.Second))
	addSystemHandler(router)
	addMetricsHandler(router)
	addServicesHandler(router)
}

func NewCustomHTTPServer(port int, enableLog bool) *CustomHTTPServer {
	// if logging is enabled :
	if enableLog {
		// Disable Console Color, you don't need console color when writing the logs to file.
		gin.DisableConsoleColor()

		// Logging to a file.
		f, _ := os.Create("gin.log")
		gin.DefaultWriter = io.MultiWriter(f)

		// Use the following code if you need to write the logs to file and console at the same time.
		// gin.DefaultWriter = io.MultiWriter(f, os.Stdout)
	}
	router := gin.Default()
	configureRouter(router)

	return &CustomHTTPServer{
		Port:            port,
		Router:          router,
		ReadTimeOutSec:  10,
		WriteTimeOutSec: 10,
		MaxHeaderBytes:  0,
	}
}

func (chs *CustomHTTPServer) Run() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", chs.Port))
	if err != nil {
		log.Fatalf("failed to create listener: %v", err)
	}
	defer listener.Close()

	srv := &http.Server{
		// Addr : fmt.Sprintf(":%d", chs.Port), // not necessary as we are providing listener
		Handler:        chs.Router, // gin.Engine is a type handler
		ReadTimeout:    time.Duration(chs.ReadTimeOutSec) * time.Second,
		WriteTimeout:   time.Duration(chs.WriteTimeOutSec) * time.Second,
		MaxHeaderBytes: chs.MaxHeaderBytes,
	}

	log.Printf("Listening and serving HTTP on %s\n", listener.Addr().String())
	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error : %v", err)
	}

	return nil
}
