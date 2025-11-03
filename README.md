# GoStats 📊

[![Go Version](https://img.shields.io/badge/Go-1.19+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/gmene009-art/gostats)](https://goreportcard.com/report/github.com/gmene009-art/gostats)
[![GoDoc](https://pkg.go.dev/badge/github.com/gmene009-art/gostats)](https://pkg.go.dev/github.com/gmene009-art/gostats)

> A powerful and comprehensive data analysis library for Go, inspired by Python's Pandas and Scikit-learn.

GoStats brings the power of data science to Go with an intuitive API, machine learning algorithms, statistical functions, and data visualizations - all with **zero external dependencies**.

## ✨ Features

- 📊 **DataFrame & Series API** - Pandas-like data structures for Go
- 📁 **CSV Support** - Read/Write CSV with automatic type detection
- 📈 **Data Visualization** - Terminal-based charts (Line, Scatter, Bar, Histogram)
- 🤖 **Machine Learning** - 4 built-in algorithms ready to use
- 📉 **Statistical Analysis** - 15+ statistical functions
- 🔗 **Data Operations** - Join, Merge, Filter, GroupBy, Sort
- 🧮 **Math Utilities** - Normalization, Standardization, Correlation
- 🚀 **High Performance** - Optimized for large datasets
- 💯 **Zero Dependencies** - Pure Go implementation

## 📦 Installation

```bash
go get github.com/gmene009-art/gostats
```

**Requirements:** Go 1.19 or higher

## 🚀 Quick Start

```go
package main

import (
    "fmt"
    "github.com/gmene009-art/gostats"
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
```

## 📖 Documentation

### Table of Contents
- [Basic Usage](#basic-usage)
- [DataFrame Operations](#dataframe-operations)
- [Statistical Analysis](#statistical-analysis)
- [Data Visualization](#data-visualization)
- [Machine Learning](#machine-learning)
- [Advanced Operations](#advanced-operations)

---

## Basic Usage

### Creating DataFrames

```go
// Create from scratch
df := gostats.NewDataFrame([]string{"Col1", "Col2", "Col3"})
df.AddRow([]interface{}{1, "A", 10.5})
df.AddRow([]interface{}{2, "B", 20.3})

// Read from CSV
df, err := gostats.ReadCSV("data.csv", true) // true = has header
if err != nil {
    log.Fatal(err)
}

// Write to CSV
df.WriteCSV("output.csv")
```

### Viewing Data

```go
// First 5 rows
df.Head(5).Print()

// Last 10 rows
df.Tail(10).Print()

// Shape (rows, columns)
rows, cols := df.Shape()
fmt.Printf("Shape: %d rows x %d columns\n", rows, cols)

// Info about DataFrame
df.Info()
```

---

## DataFrame Operations

### Selecting Data

```go
// Select specific columns
subset, _ := df.Select("Name", "Age")
subset.Print()

// Get a column as Series
series, _ := df.GetColumn("Salary")
fmt.Println(series.Data)
```

### Filtering Data

```go
// Filter rows based on condition
filtered, _ := df.Filter("Age", func(v interface{}) bool {
    age, ok := v.(float64)
    return ok && age > 30
})

// Filter by salary range
highEarners, _ := df.Filter("Salary", func(v interface{}) bool {
    salary, ok := v.(float64)
    return ok && salary >= 60000
})
```

### Sorting

```go
// Sort ascending
df.Sort("Age", true)

// Sort descending
df.Sort("Salary", false)
```

### Grouping

```go
// Group by department
groups, _ := df.GroupBy("Department")

for dept, group := range groups {
    fmt.Printf("Department: %v\n", dept)
    group.Print()
}
```

### Handling Missing Values

```go
// Drop rows with missing values
cleanDF := df.DropNA()

// Fill missing values
df.FillNA("Age", 25.0)
df.FillNA("Name", "Unknown")
```

---

## Statistical Analysis

### Descriptive Statistics

```go
// Get complete statistics for all numeric columns
stats := df.Describe()

for col, s := range stats {
    fmt.Printf("\n%s Statistics:\n", col)
    fmt.Printf("  Count:    %d\n", s.Count)
    fmt.Printf("  Mean:     %.2f\n", s.Mean)
    fmt.Printf("  Median:   %.2f\n", s.Median)
    fmt.Printf("  Mode:     %.2f\n", s.Mode)
    fmt.Printf("  Std Dev:  %.2f\n", s.StdDev)
    fmt.Printf("  Variance: %.2f\n", s.Variance)
    fmt.Printf("  Min:      %.2f\n", s.Min)
    fmt.Printf("  Max:      %.2f\n", s.Max)
    fmt.Printf("  Q25:      %.2f\n", s.Q25)
    fmt.Printf("  Q75:      %.2f\n", s.Q75)
    fmt.Printf("  IQR:      %.2f\n", s.IQR)
    fmt.Printf("  Skewness: %.2f\n", s.Skewness)
    fmt.Printf("  Kurtosis: %.2f\n", s.Kurtosis)
}
```

### Basic Statistics

```go
// Mean
mean, _ := df.Mean("Salary")

// Sum
total, _ := df.Sum("Sales")

// Correlation between two columns
corr, _ := df.Correlation("Age", "Salary")
fmt.Printf("Correlation: %.3f\n", corr)

// Correlation matrix
corrMatrix, _ := df.CorrelationMatrix()
for col1, row := range corrMatrix {
    for col2, val := range row {
        fmt.Printf("%s vs %s: %.3f\n", col1, col2, val)
    }
}
```

### Data Normalization

```go
// Min-Max normalization (0-1 range)
df.Normalize("Salary")

// Z-score standardization
df.Standardize("Age")
```

### Custom Functions

```go
// Apply custom function to a column
df.ApplyFunction("Salary", func(v interface{}) interface{} {
    if salary, ok := v.(float64); ok {
        return salary * 1.1 // 10% increase
    }
    return v
})
```

---

## Data Visualization

### Creating Charts

```go
// Scatter plot
chart, _ := df.Plot("Age", "Salary", "scatter", "Age vs Salary")
chart.Display()

// Line plot
lineChart, _ := df.Plot("Month", "Revenue", "line", "Revenue Trend")
lineChart.Display()

// Bar chart
barChart, _ := df.Plot("Category", "Count", "bar", "Categories")
barChart.Display()

// Histogram
histChart, _ := df.Plot("", "Age", "hist", "Age Distribution")
histChart.Display()
```

### Customizing Charts

```go
chart, _ := df.Plot("X", "Y", "scatter", "My Chart")
chart.Width = 100
chart.Height = 30
chart.Display()

// Save chart as JSON
chart.SaveAsJSON("chart.json")
```

---

## Machine Learning

### 1. Linear Regression

Perfect for predicting continuous values.

```go
// Fit model
model, err := df.FitLinearRegression("Age", "Salary")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Equation: y = %.2fx + %.2f\n", model.Slope, model.Intercept)
fmt.Printf("R-squared: %.3f\n", model.RSquared)

// Make predictions
prediction := model.Predict(32.0) // Predict salary for age 32
fmt.Printf("Predicted Salary: %.2f\n", prediction)
```

### 2. K-Means Clustering

Unsupervised learning for grouping similar data points.

```go
// Prepare data
data := [][]float64{
    {1.0, 2.0}, {1.5, 1.8}, {5.0, 8.0},
    {8.0, 8.0}, {1.0, 0.6}, {9.0, 11.0},
    {8.0, 2.0}, {10.0, 2.0}, {9.0, 3.0},
}

// Create and train model
kmeans := gostats.NewKMeans(3, 100) // 3 clusters, 100 iterations
err := kmeans.Fit(data)
if err != nil {
    log.Fatal(err)
}

// Predict cluster for new point
cluster := kmeans.Predict([]float64{2.0, 2.0})
fmt.Printf("Point belongs to cluster: %d\n", cluster)

// Print cluster centers
for i, center := range kmeans.Centers {
    fmt.Printf("Cluster %d center: %v\n", i, center)
}
```

### 3. Naive Bayes Classifier

Simple and effective for classification tasks.

```go
// Training data
X := [][]interface{}{
    {"sunny", "hot", "high", "weak"},
    {"sunny", "hot", "high", "strong"},
    {"overcast", "hot", "high", "weak"},
    {"rainy", "mild", "high", "weak"},
    {"rainy", "cool", "normal", "weak"},
    {"rainy", "cool", "normal", "strong"},
    {"overcast", "cool", "normal", "strong"},
    {"sunny", "mild", "high", "weak"},
    {"sunny", "cool", "normal", "weak"},
    {"rainy", "mild", "normal", "weak"},
}

y := []interface{}{"no", "no", "yes", "yes", "yes", "no", "yes", "no", "yes", "yes"}

// Train model
nb := gostats.NewNaiveBayes()
nb.Fit(X, y)

// Make prediction
prediction := nb.Predict([]interface{}{"sunny", "cool", "high", "strong"})
fmt.Printf("Prediction: %v\n", prediction)
```

### 4. Decision Tree

Rule-based classification for interpretable models.

```go
// Training data
X := [][]float64{
    {2.7, 2.5}, {1.4, 2.3}, {3.3, 4.4},
    {1.3, 1.8}, {3.0, 3.0}, {7.6, 2.7},
    {5.3, 2.9}, {6.9, 1.7}, {8.6, -0.2},
}

y := []interface{}{"A", "A", "A", "A", "B", "B", "B", "B", "B"}

// Train model
tree := gostats.NewDecisionTree(5, 1) // max_depth=5, min_size=1
tree.Fit(X, y)

// Predict
prediction := tree.Predict([]float64{3.0, 4.0})
fmt.Printf("Prediction: %v\n", prediction)
```

---

## Advanced Operations

### Join Operations

```go
// Inner Join
df1, _ := gostats.ReadCSV("employees.csv", true)
df2, _ := gostats.ReadCSV("departments.csv", true)

inner, _ := df1.Join(df2, "dept_id", "id", "inner")

// Left Join
left, _ := df1.Join(df2, "dept_id", "id", "left")

// Right Join
right, _ := df1.Join(df2, "dept_id", "id", "right")

// Outer Join (Full)
outer, _ := df1.Join(df2, "dept_id", "id", "outer")
```

### Concatenating DataFrames

```go
df1 := gostats.NewDataFrame([]string{"A", "B"})
df1.AddRow([]interface{}{1, 2})

df2 := gostats.NewDataFrame([]string{"A", "B"})
df2.AddRow([]interface{}{3, 4})

// Concatenate vertically
combined, _ := gostats.Concat(df1, df2)
combined.Print()
```

---

## 📊 Complete Example

Here's a complete example demonstrating multiple features:

```go
package main

import (
    "fmt"
    "log"
    "github.com/gmene009-art/gostats"
)

func main() {
    // 1. Load data
    df, err := gostats.ReadCSV("sales_data.csv", true)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("=== DATA OVERVIEW ===")
    df.Info()
    df.Head(10).Print()

    // 2. Clean data
    df = df.DropNA()
    df.FillNA("discount", 0.0)

    // 3. Statistical analysis
    fmt.Println("\n=== STATISTICS ===")
    stats := df.Describe()
    for col, s := range stats {
        fmt.Printf("%s: Mean=%.2f, StdDev=%.2f\n", col, s.Mean, s.StdDev)
    }

    // 4. Correlation analysis
    corr, _ := df.Correlation("price", "sales")
    fmt.Printf("\nPrice-Sales Correlation: %.3f\n", corr)

    // 5. Data visualization
    fmt.Println("\n=== VISUALIZATIONS ===")
    chart, _ := df.Plot("price", "sales", "scatter", "Price vs Sales")
    chart.Display()

    // 6. Machine Learning - Predict sales
    fmt.Println("\n=== PREDICTION MODEL ===")
    model, _ := df.FitLinearRegression("price", "sales")
    fmt.Printf("Model: sales = %.2f * price + %.2f\n", model.Slope, model.Intercept)
    fmt.Printf("R²: %.3f\n", model.RSquared)

    prediction := model.Predict(100.0)
    fmt.Printf("Predicted sales at price $100: %.2f units\n", prediction)

    // 7. Clustering customers
    fmt.Println("\n=== CUSTOMER SEGMENTATION ===")
    // Prepare data for clustering
    data := make([][]float64, len(df.Data))
    for i, row := range df.Data {
        data[i] = []float64{
            row[2].(float64), // age
            row[4].(float64), // spending
        }
    }

    kmeans := gostats.NewKMeans(3, 100)
    kmeans.Fit(data)
    fmt.Println("Customer segments created!")

    // 8. Save results
    df.WriteCSV("cleaned_sales_data.csv")
    chart.SaveAsJSON("sales_chart.json")

    fmt.Println("\n✅ Analysis complete!")
}
```

---

## 🎯 Use Cases

- **Business Analytics**: Sales analysis, customer segmentation, trend forecasting
- **Scientific Research**: Statistical analysis, data visualization, hypothesis testing
- **Financial Analysis**: Stock prediction, risk assessment, portfolio optimization
- **IoT & Sensors**: Time series analysis, anomaly detection
- **ETL Pipelines**: Data transformation, cleaning, aggregation
- **Web Analytics**: User behavior analysis, A/B testing
- **Machine Learning**: Model training, prediction, clustering

---

## 📚 API Reference

### DataFrame Methods

| Method | Description |
|--------|-------------|
| `NewDataFrame(columns)` | Create new DataFrame |
| `AddRow(row)` | Add a row |
| `Head(n)` | First n rows |
| `Tail(n)` | Last n rows |
| `Shape()` | Get dimensions |
| `Info()` | DataFrame information |
| `Print()` | Display DataFrame |
| `Select(columns...)` | Select columns |
| `Filter(col, condition)` | Filter rows |
| `Sort(col, ascending)` | Sort data |
| `GroupBy(col)` | Group data |
| `Join(other, leftOn, rightOn, type)` | Join DataFrames |
| `Describe()` | Descriptive statistics |
| `Mean(col)` | Calculate mean |
| `Sum(col)` | Calculate sum |
| `Correlation(col1, col2)` | Pearson correlation |
| `CorrelationMatrix()` | Full correlation matrix |
| `Normalize(col)` | Min-Max scaling |
| `Standardize(col)` | Z-score standardization |
| `DropNA()` | Remove missing values |
| `FillNA(col, value)` | Fill missing values |
| `ApplyFunction(col, fn)` | Apply custom function |
| `Plot(x, y, type, title)` | Create visualization |
| `FitLinearRegression(x, y)` | Train linear model |
| `ReadCSV(path, hasHeader)` | Read CSV file |
| `WriteCSV(path)` | Write CSV file |

---

## 🤝 Contributing

Contributions are welcome! Here's how you can help:

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

### Areas for Contribution
- 📝 Documentation improvements
- 🐛 Bug fixes
- ✨ New features
- 🧪 More test coverage
- 📊 Additional ML algorithms
- 🎨 Better visualizations

---

## 🗺️ Roadmap

### Version 1.1
- [ ] GPU acceleration for large datasets
- [ ] Parallel processing for operations
- [ ] More chart types (Pie, Box plots)

### Version 1.2
- [ ] Additional ML algorithms (SVM, Random Forest)
- [ ] Neural network support
- [ ] Model persistence (save/load)

### Version 1.3
- [ ] Time series analysis
- [ ] Rolling windows
- [ ] Date/time handling

### Version 2.0
- [ ] Distributed computing support
- [ ] Integration with databases
- [ ] Real-time data streaming

---

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 🙏 Acknowledgments

Inspired by:
- [Pandas](https://pandas.pydata.org/) - Python Data Analysis Library
- [Scikit-learn](https://scikit-learn.org/) - Machine Learning in Python
- [NumPy](https://numpy.org/) - Scientific Computing

---

## 📧 Contact

- GitHub: [@gmene009-art](https://github.com/gmene009-art)
- Issues: [Report a bug](https://github.com/gmene009-art/gostats/issues)

---

## ⭐ Show Your Support

If this library helped you, please consider:
- ⭐ **Star** this repository
- 🐦 **Share** on social media
- 📝 **Write** a blog post about it
- 💬 **Tell** your friends and colleagues

**Made with ❤️ for the Go community**

---

<div align="center">

**[Documentation](https://pkg.go.dev/github.com/gmene009-art/gostats)** • 
**[Examples](./examples)** • 
**[Issues](https://github.com/gmene009-art/gostats/issues)** • 
**[Discussions](https://github.com/gmene009-art/gostats/discussions)**

</div>
