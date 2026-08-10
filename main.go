package main

// package main тест test
import (
	"fmt"
	"martaller/feature1"
	"martaller/feature2"
	"martaller/feature_postgres/simple_connection"
)

func main() {
	fmt.Println("Hello git!")
	feature1.Feature1()
	feature2.Feature2()
	simple_connection.CheckConnection()
}
