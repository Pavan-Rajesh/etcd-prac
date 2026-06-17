package main

import (
	"context"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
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

	// Create 10 second lease
	leaseResp, err := cli.Grant(context.Background(), 10)
	if err != nil {
		log.Fatal(err)
	}

	// Register service
	_, err = cli.Put(
		context.Background(),
		"/services/payment-service/instance-1",
		"localhost:8080",
		clientv3.WithLease(leaseResp.ID),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Keep lease alive
	ch, err := cli.KeepAlive(
		context.Background(),
		leaseResp.ID,
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("payment-service registered")

	for range ch {
		// Keep lease alive forever
	}
}
