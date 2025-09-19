package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	graphql2 "test_Ozon/backend/internal/graphql"
	"test_Ozon/backend/internal/pubsub"
	"test_Ozon/backend/internal/service/post"
	inmemorystorage "test_Ozon/backend/internal/storage/in-memory"
	"test_Ozon/backend/internal/storage/postgres"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	envStorage := os.Getenv("STORAGE")
	switch envStorage {
	case "postgres":
		fmt.Printf("env postgres storage")

		databaseURL := os.Getenv("DATABASE_URL")
		m, err := migrate.New("file://"+os.Getenv("MIGRATIONS_PATH"), databaseURL)
		if err != nil {
			log.Fatalf("unable to create migrations instance: %v", err)
		}

		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("unable to run migrations: %v", err)
		}
		postgresStorage, err := postgres.NewPostgresStorage(databaseURL)
		if err != nil {
			log.Fatal(err)
		}
		servicePosts := post.NewPostService(postgresStorage)

		// Subscription Manager (для комментариев)
		subscriptions := pubsub.NewSubscriptionManager()

		// Резолвер со всеми зависимостями
		resolver := &graphql2.Resolver{
			Service: servicePosts,
			PubSub:  subscriptions,
		}

		srv := handler.NewDefaultServer(graphql2.NewExecutableSchema(graphql2.Config{Resolvers: resolver}))

		http.Handle("/", playground.Handler("GraphQL playground", "/query"))
		http.Handle("/query", srv)

		log.Println("connect to http://localhost:8000/ for GraphQL playground")
		log.Fatal(http.ListenAndServe(":8000", nil))
	case "memory":
		fmt.Printf("env memory")
		memoryStorage := inmemorystorage.NewMemoryStorage()
		servicePosts := post.NewPostService(memoryStorage)
		subscriptions := pubsub.NewSubscriptionManager()
		resolver := &graphql2.Resolver{
			Service: servicePosts,
			PubSub:  subscriptions,
		}
		srv := handler.NewDefaultServer(graphql2.NewExecutableSchema(graphql2.Config{Resolvers: resolver}))
		http.Handle("/", playground.Handler("GraphQL playground", "/query"))
		http.Handle("/query", srv)
		log.Println("connect to http://localhost:8000/ for GraphQL playground (memory mode)")
		log.Fatal(http.ListenAndServe(":8000", nil))
	default:
		log.Println("unknown storage type:", envStorage)
		return
	}

}
