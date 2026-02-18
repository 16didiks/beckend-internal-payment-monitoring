package http

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/config"
	"github.com/durianpay/fullstack-boilerplate/internal/openapigen"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	oapinethttpmw "github.com/oapi-codegen/nethttp-middleware"
	"github.com/rs/cors"
)

type Server struct {
	router http.Handler
}

const (
	readTimeout  = 10
	writeTimeout = 10
	idleTimeout  = 60
)

func NewServer(apiHandler openapigen.ServerInterface, openapiYamlPath string) *Server {
	swagger, err := openapigen.GetSwagger()
	if err != nil {
		log.Fatalf("failed to load swagger: %v", err)
	}

	r := chi.NewRouter()

	r.Route("/", func(api chi.Router) {
		api.Use(oapinethttpmw.OapiRequestValidatorWithOptions(
			swagger,
			&oapinethttpmw.Options{
				Options: openapi3filter.Options{
					AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {

						// Skip if no security required
						if input.SecuritySchemeName == "" {
							return nil
						}

						authHeader := input.RequestValidationInput.Request.Header.Get("Authorization")
						if authHeader == "" {
							return fmt.Errorf("missing Authorization header")
						}

						parts := strings.Split(authHeader, " ")
						if len(parts) != 2 || parts[0] != "Bearer" {
							return fmt.Errorf("invalid Authorization format")
						}

						tokenString := parts[1]

						token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
							return []byte(config.JwtSecret), nil
						})

						if err != nil || !token.Valid {
							return fmt.Errorf("invalid or expired token")
						}

						return nil
					},
				},
				DoNotValidateServers:  true,
				SilenceServersWarning: true,
			},
		))

		openapigen.HandlerFromMux(apiHandler, api)
	})

	// ✅ CORS Middleware (IMPORTANT)
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // safe for assignment
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handlerWithCors := c.Handler(r)

	return &Server{
		router: handlerWithCors,
	}
}

func (s *Server) Start(addr string) {
	service := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  readTimeout * time.Second,
		WriteTimeout: writeTimeout * time.Second,
		IdleTimeout:  idleTimeout * time.Second,
	}

	go func() {
		log.Printf("listening on %s", addr)
		err := service.ListenAndServe()
		if err != nil {
			log.Fatal(err.Error())
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	log.Println("Shutting down gracefully...")

	const shutdownTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := service.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	log.Println("Server stopped cleanly ✔")
}

func (s *Server) Routes() http.Handler {
	return s.router
}
