package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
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
	Port int
	ReadTimeOutSec int
	WriteTimeOutSec int
	MaxHeaderBytes int
	Router *gin.Engine
}


func addSystemHandler(router *gin.Engine) {
	router.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "pong");
	});
}

func addMetricsHandler(router *gin.Engine) {
	// TODO
}

func addServicesHandler(router *gin.Engine) {
	// TODO
}

func configureRouter(router *gin.Engine) {
	addSystemHandler(router)
	addMetricsHandler(router)
	addServicesHandler(router)
}

func NewCustomHTTPServer(port int) *CustomHTTPServer {
	router := gin.Default();
	configureRouter(router);
	
	return &CustomHTTPServer{
		Port: port,
		Router: router,
		ReadTimeOutSec: 10,
		WriteTimeOutSec: 10,
		MaxHeaderBytes: 0,
	}
}


func (chs *CustomHTTPServer) Run() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", chs.Port));
	if err != nil {
		log.Fatalf("failed to create listener: %v", err)
	}
	defer listener.Close();

	srv := &http.Server{
		// Addr : fmt.Sprintf(":%d", chs.Port), // not necessary as we are providing listener
		Handler: chs.Router, // gin.Engine is a type handler
		ReadTimeout: time.Duration(chs.ReadTimeOutSec) * time.Second,
		WriteTimeout: time.Duration(chs.WriteTimeOutSec)*time.Second,
		MaxHeaderBytes: chs.MaxHeaderBytes,
	}

	log.Printf("Listening and serving HTTP on %s\n", listener.Addr().String());
	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error : %v", err)
	}

	return nil;
}