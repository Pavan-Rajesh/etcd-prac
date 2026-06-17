package main

import (
	"context"
	"fmt"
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

	watchChan := cli.Watch(
		context.Background(),
		"/services/payment-service/",
		clientv3.WithPrefix(),
	)

	for watchResp := range watchChan {
		for _, event := range watchResp.Events {
			fmt.Printf(
				"Event=%s Key=%s Value=%s\n",
				event.Type,
				event.Kv.Key,
				event.Kv.Value,
			)
		}
	}
}
