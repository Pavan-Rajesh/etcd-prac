package main

import (
	"context"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
)

func main() {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{
			"localhost:2379",
			"localhost:3379",
			"localhost:4379",
		},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	// Lease/session
	session, err := concurrency.NewSession(cli, concurrency.WithTTL(5))
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Election namespace
	election := concurrency.NewElection(
		session,
		"/leaders/payment-service",
	)

	log.Println("Competing for leadership...")

	err = election.Campaign(
		context.Background(),
		"instance-1",
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("I AM THE LEADER")

	for {
		log.Println("Running settlement job...")
		time.Sleep(60 * time.Second)
	}
}
