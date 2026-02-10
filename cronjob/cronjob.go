package cronjob

import (
	service "Grpctest/Service"
	"Grpctest/proto"
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func CronJobforOrders(serv service.ServiceBorrow) {
	// 1. Create a new cron scheduler
	c := cron.New()

	// 2. Add a job
	// "@every 1m" means it runs every minute
	// "0 0 * * *" would be midnight every day
	_, err := c.AddFunc("@every 1m", func() {
		fmt.Println("Cron Job Started: Fetching Fulfilled Orders...")

		// Create a context with a timeout for the background task
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := serv.UpdateBorrowed(ctx, &proto.BorrowedBooks{})
		if err != nil {
			fmt.Println("Cron Error:", err)
			return
		}

		// Do something with the orders (e.g., generate a report or send emails)
	})

	if err != nil {
		fmt.Println("Error scheduling cron:", err)
	}

	// 3. Start the cron scheduler (non-blocking)
	c.Start()
}
