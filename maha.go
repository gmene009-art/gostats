package main

import (
    "fmt"
)

func main() {
    // Create a DataFrame
    df := gostats.NewDataFrame([]string{"Name", "Age", "Salary"})
    
    df.AddRow([]interface{}{"Ahmed", 25, 50000.0})
    df.AddRow([]interface{}{"Sara", 30, 60000.0})
    df.AddRow([]interface{}{"Omar", 35, 70000.0})
    df.AddRow([]interface{}{"Fatima", 28, 55000.0})
    
    // Display data
    df.Print()
    
    // Calculate statistics
    mean, _ := df.Mean("Salary")
    fmt.Printf("Average Salary: %.2f\n", mean)
    
    // Get descriptive statistics
    stats := df.Describe()
    fmt.Println(stats)
}
