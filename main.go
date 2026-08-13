package main

// package main тест test
import (
	"context"
	"fmt"
	"martaller/feature_postgres/simple_connection"
	"martaller/feature_postgres/simple_sql"
	"time"
)

func main() {
	ctx := context.Background()
	conn, err := simple_connection.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}
	if err := simple_sql.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	/* if err := simple_sql.InsertRow(
		ctx,
		conn,
		"Обед",
		"Покушац",
		false,
		time.Now(),
	); err != nil {
		panic(err)
	}
	*/

	//обновление
	/*if err := simple_sql.UpdateRow(ctx, conn); err != nil {
		panic(err)
	}*/
	//удаление
	/*if err := simple_sql.DeleteRow(ctx, conn); err != nil {
		panic(err)
	}*/

	tasks, err := simple_sql.SelectRows(ctx, conn)
	if err != nil {
		panic(err)
	}

	for _, task := range tasks {
		if task.Id == 1 {
			task.Title = "Покормить кошку"
			task.Description = "Отсыпать кошке 30г корма"
			task.Completed = true
			now := time.Now()
			task.CompletedAt = &now

			if err := simple_sql.UpdateTask(ctx, conn, task); err != nil {
				panic(err)
			}
			break
		}
	}

	fmt.Println("Заебок!")
}
