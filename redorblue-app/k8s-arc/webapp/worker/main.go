package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"
	"golang.org/x/net/context"
)

type Vote struct {
	Vote    string `json:"vote"`
	VoterID string `json:"voter_id"`
}

func main() {
	ctx := context.Background()

	// get the DB values from the environment variable, if not found use the default value
	dbUser := os.Getenv("DB_USER_NAME")
	dbPass := os.Getenv("DB_USER_PWD")
	dbUrl := os.Getenv("DB_URL")
	pgUrl := fmt.Sprintf("postgres://%s:%s@%s/postgres?sslmode=disable", dbUser, dbPass, dbUrl)

	if dbUser == "" || dbPass == "" || dbUrl == "" {
		pgUrl = "postgres://postgres:postgres@db/postgres?sslmode=disable"
	}

	pgsql, err := openDbConnection(pgUrl)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to DB: %v\n", err)
		os.Exit(1)
	}
	defer pgsql.Close()

	// get the REDIS_URL from the environment variable, if not found use the default value
	redisUrl := os.Getenv("REDIS_URL")
	if redisUrl == "" {
		redisUrl = "redis://redis:6379/0"
	}
	redisClient, err := openRedisConnection(redisUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Redis: %v\n", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	for {
		time.Sleep(100 * time.Millisecond)

		jsonStr, err := redisClient.LPop(ctx, "votes").Result()

		if err == redis.Nil {
			_, err = pgsql.Exec("SELECT 1")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error keeping DB connection alive: %v\n", err)
			}
			continue
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading from Redis: %v\n", err)
			continue
		}

		var vote Vote
		err = json.Unmarshal([]byte(jsonStr), &vote)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error unmarshalling JSON: %v\n", err)
			continue
		}

		fmt.Printf("Processing vote for '%s' by '%s'\n", vote.Vote, vote.VoterID)

		updateVote(pgsql, vote.VoterID, vote.Vote)
	}
}

func openDbConnection(connectionString string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for {
		db, err = sql.Open("postgres", connectionString)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		fmt.Fprintf(os.Stderr, "Waiting for db: %v\n", err)
		time.Sleep(1 * time.Second)
	}

	fmt.Println("Connected to db")

	return db, nil
}

func openRedisConnection(redisUrl string) (*redis.Client, error) {

	options, err := redis.ParseURL(redisUrl)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(options)

	for {
		_, err := client.Ping(context.Background()).Result()
		if err == nil {
			break
		}
		fmt.Fprintf(os.Stderr, "Waiting for redis: %v\n", err)
		time.Sleep(1 * time.Second)
	}

	fmt.Println("Connected to redis")
	return client, nil

}

func updateVote(db *sql.DB, voterID, vote string) {
	_, err := db.Exec("INSERT INTO votes (id, vote) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET vote=EXCLUDED.vote", voterID, vote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error inserting vote: %v\n", err)
	}
}
