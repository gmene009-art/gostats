package main

import (
	"fmt"
	"github.com/gmene009-art/gostats"
)

func main() {
	// إنشاء DataFrame
	df := gostats.NewDataFrame([]string{"Name", "Age", "Salary"})
	
	df.AddRow([]interface{}{"Ahmed", 25, 50000.0})
	df.AddRow([]interface{}{"Sara", 30, 60000.0})
	df.AddRow([]interface{}{"Omar", 35, 70000.0})
	df.AddRow([]interface{}{"Fatima", 28, 55000.0})
	
	// عرض البيانات
	fmt.Println("=== DataFrame ===")
	df.Print()
	
	// الإحصائيات
	fmt.Println("\n=== Statistics ===")
	stats := df.Describe()
	for col, s := range stats {
		fmt.Printf("%s:\n", col)
		fmt.Printf("  Mean: %.2f\n", s.Mean)
		fmt.Printf("  StdDev: %.2f\n", s.StdDev)
		fmt.Printf("  Min: %.2f\n", s.Min)
		fmt.Printf("  Max: %.2f\n\n", s.Max)
	}
	
	// التصورات
	fmt.Println("=== Chart ===")
	chart, _ := df.Plot("Age", "Salary", "scatter", "Age vs Salary")
	chart.Display()
}
