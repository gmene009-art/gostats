package gostats

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============================================================
// هياكل البيانات الأساسية
// ============================================================

// DataFrame هيكل البيانات الرئيسي
type DataFrame struct {
	Columns []string
	Data    [][]interface{}
	Index   []int
}

// Series سلسلة بيانات واحدة
type Series struct {
	Name   string
	Data   []interface{}
	Index  []int
	DType  string
}

// Stats إحصائيات وصفية
type Stats struct {
	Mean     float64
	Median   float64
	Mode     float64
	StdDev   float64
	Variance float64
	Min      float64
	Max      float64
	Sum      float64
	Count    int
	Q25      float64
	Q75      float64
	IQR      float64
	Skewness float64
	Kurtosis float64
}

// ============================================================
// إنشاء وقراءة البيانات
// ============================================================

// NewDataFrame إنشاء DataFrame جديد
func NewDataFrame(columns []string) *DataFrame {
	return &DataFrame{
		Columns: columns,
		Data:    make([][]interface{}, 0),
		Index:   make([]int, 0),
	}
}

// AddRow إضافة صف جديد
func (df *DataFrame) AddRow(row []interface{}) error {
	if len(row) != len(df.Columns) {
		return errors.New("عدد القيم لا يتطابق مع عدد الأعمدة")
	}
	df.Data = append(df.Data, row)
	df.Index = append(df.Index, len(df.Data)-1)
	return nil
}

// ReadCSV قراءة ملف CSV
func ReadCSV(filepath string, hasHeader bool) (*DataFrame, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, errors.New("الملف فارغ")
	}

	var columns []string
	var dataStart int

	if hasHeader {
		columns = records[0]
		dataStart = 1
	} else {
		columns = make([]string, len(records[0]))
		for i := range columns {
			columns[i] = fmt.Sprintf("Col%d", i)
		}
		dataStart = 0
	}

	df := NewDataFrame(columns)

	for i := dataStart; i < len(records); i++ {
		row := make([]interface{}, len(records[i]))
		for j, val := range records[i] {
			// محاولة تحويل إلى رقم
			if num, err := strconv.ParseFloat(val, 64); err == nil {
				row[j] = num
			} else {
				row[j] = val
			}
		}
		df.AddRow(row)
	}

	return df, nil
}

// WriteCSV كتابة DataFrame إلى CSV
func (df *DataFrame) WriteCSV(filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(df.Columns); err != nil {
		return err
	}

	for _, row := range df.Data {
		strRow := make([]string, len(row))
		for i, val := range row {
			strRow[i] = fmt.Sprintf("%v", val)
		}
		if err := writer.Write(strRow); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// عرض وفحص البيانات
// ============================================================

// Head عرض أول n صف
func (df *DataFrame) Head(n int) *DataFrame {
	if n > len(df.Data) {
		n = len(df.Data)
	}
	result := NewDataFrame(df.Columns)
	for i := 0; i < n; i++ {
		result.AddRow(df.Data[i])
	}
	return result
}

// Tail عرض آخر n صف
func (df *DataFrame) Tail(n int) *DataFrame {
	if n > len(df.Data) {
		n = len(df.Data)
	}
	result := NewDataFrame(df.Columns)
	start := len(df.Data) - n
	for i := start; i < len(df.Data); i++ {
		result.AddRow(df.Data[i])
	}
	return result
}

// Print طباعة DataFrame
func (df *DataFrame) Print() {
	fmt.Println(strings.Join(df.Columns, "\t"))
	fmt.Println(strings.Repeat("-", len(df.Columns)*15))
	for _, row := range df.Data {
		rowStr := make([]string, len(row))
		for i, val := range row {
			rowStr[i] = fmt.Sprintf("%v", val)
		}
		fmt.Println(strings.Join(rowStr, "\t"))
	}
	fmt.Printf("\n[%d rows x %d columns]\n", len(df.Data), len(df.Columns))
}

// Shape الحصول على أبعاد DataFrame
func (df *DataFrame) Shape() (rows, cols int) {
	return len(df.Data), len(df.Columns)
}

// Info معلومات عن DataFrame
func (df *DataFrame) Info() {
	rows, cols := df.Shape()
	fmt.Printf("DataFrame Info:\n")
	fmt.Printf("Rows: %d\n", rows)
	fmt.Printf("Columns: %d\n", cols)
	fmt.Println("\nColumn Details:")
	
	for i, col := range df.Columns {
		dtype := "mixed"
		nullCount := 0
		if len(df.Data) > 0 {
			sample := df.Data[0][i]
			switch sample.(type) {
			case int, int64, float64, float32:
				dtype = "numeric"
			case string:
				dtype = "string"
			case bool:
				dtype = "boolean"
			}
			
			for _, row := range df.Data {
				if row[i] == nil || row[i] == "" {
					nullCount++
				}
			}
		}
		fmt.Printf("  %s: %s (null: %d)\n", col, dtype, nullCount)
	}
}

// ============================================================
// اختيار ومعالجة البيانات
// ============================================================

// Select اختيار أعمدة محددة
func (df *DataFrame) Select(columns ...string) (*DataFrame, error) {
	indices := make([]int, 0)
	for _, col := range columns {
		idx := df.getColumnIndex(col)
		if idx == -1 {
			return nil, fmt.Errorf("العمود %s غير موجود", col)
		}
		indices = append(indices, idx)
	}

	result := NewDataFrame(columns)
	for _, row := range df.Data {
		newRow := make([]interface{}, len(indices))
		for i, idx := range indices {
			newRow[i] = row[idx]
		}
		result.AddRow(newRow)
	}
	return result, nil
}

// Filter تصفية الصفوف حسب شرط
func (df *DataFrame) Filter(column string, condition func(interface{}) bool) (*DataFrame, error) {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return nil, fmt.Errorf("العمود %s غير موجود", column)
	}

	result := NewDataFrame(df.Columns)
	for _, row := range df.Data {
		if condition(row[idx]) {
			result.AddRow(row)
		}
	}
	return result, nil
}

// GetColumn الحصول على عمود كـ Series
func (df *DataFrame) GetColumn(column string) (*Series, error) {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return nil, fmt.Errorf("العمود %s غير موجود", column)
	}

	data := make([]interface{}, len(df.Data))
	for i, row := range df.Data {
		data[i] = row[idx]
	}

	return &Series{
		Name:  column,
		Data:  data,
		Index: df.Index,
	}, nil
}

// DropNA حذف الصفوف التي تحتوي على قيم فارغة
func (df *DataFrame) DropNA() *DataFrame {
	result := NewDataFrame(df.Columns)
	for _, row := range df.Data {
		hasNA := false
		for _, val := range row {
			if val == nil || val == "" {
				hasNA = true
				break
			}
		}
		if !hasNA {
			result.AddRow(row)
		}
	}
	return result
}

// FillNA ملء القيم الفارغة بقيمة محددة
func (df *DataFrame) FillNA(column string, value interface{}) error {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return fmt.Errorf("العمود %s غير موجود", column)
	}

	for i := range df.Data {
		if df.Data[i][idx] == nil || df.Data[i][idx] == "" {
			df.Data[i][idx] = value
		}
	}
	return nil
}

// ============================================================
// الإحصائيات المتقدمة
// ============================================================

// Describe الإحصائيات الوصفية لجميع الأعمدة الرقمية
func (df *DataFrame) Describe() map[string]*Stats {
	result := make(map[string]*Stats)
	for i, col := range df.Columns {
		nums := df.getNumericColumn(i)
		if len(nums) > 0 {
			result[col] = CalculateStats(nums)
		}
	}
	return result
}

// CalculateStats حساب الإحصائيات المتقدمة
func CalculateStats(data []float64) *Stats {
	if len(data) == 0 {
		return nil
	}

	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	stats := &Stats{Count: len(data), Min: sorted[0], Max: sorted[len(sorted)-1]}

	// Mean & Sum
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	stats.Mean = sum / float64(len(data))
	stats.Sum = sum

	// Median
	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		stats.Median = (sorted[mid-1] + sorted[mid]) / 2
	} else {
		stats.Median = sorted[mid]
	}

	// Quartiles & IQR
	stats.Q25 = percentile(sorted, 0.25)
	stats.Q75 = percentile(sorted, 0.75)
	stats.IQR = stats.Q75 - stats.Q25

	// Variance & Standard Deviation
	variance := 0.0
	for _, v := range data {
		variance += math.Pow(v-stats.Mean, 2)
	}
	stats.Variance = variance / float64(len(data))
	stats.StdDev = math.Sqrt(stats.Variance)

	// Skewness
	skew := 0.0
	for _, v := range data {
		skew += math.Pow((v-stats.Mean)/stats.StdDev, 3)
	}
	stats.Skewness = skew / float64(len(data))

	// Kurtosis
	kurt := 0.0
	for _, v := range data {
		kurt += math.Pow((v-stats.Mean)/stats.StdDev, 4)
	}
	stats.Kurtosis = kurt/float64(len(data)) - 3

	// Mode
	freq := make(map[float64]int)
	maxFreq := 0
	for _, v := range data {
		freq[v]++
		if freq[v] > maxFreq {
			maxFreq = freq[v]
			stats.Mode = v
		}
	}

	return stats
}

// Sum مجموع عمود
func (df *DataFrame) Sum(column string) (float64, error) {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return 0, fmt.Errorf("العمود %s غير موجود", column)
	}
	nums := df.getNumericColumn(idx)
	sum := 0.0
	for _, v := range nums {
		sum += v
	}
	return sum, nil
}

// Mean متوسط عمود
func (df *DataFrame) Mean(column string) (float64, error) {
	sum, err := df.Sum(column)
	if err != nil {
		return 0, err
	}
	idx := df.getColumnIndex(column)
	nums := df.getNumericColumn(idx)
	if len(nums) == 0 {
		return 0, errors.New("لا توجد قيم رقمية")
	}
	return sum / float64(len(nums)), nil
}

// Correlation حساب معامل الارتباط بين عمودين
func (df *DataFrame) Correlation(col1, col2 string) (float64, error) {
	idx1 := df.getColumnIndex(col1)
	idx2 := df.getColumnIndex(col2)
	
	if idx1 == -1 || idx2 == -1 {
		return 0, errors.New("أحد الأعمدة غير موجود")
	}

	x := df.getNumericColumn(idx1)
	y := df.getNumericColumn(idx2)

	if len(x) != len(y) || len(x) == 0 {
		return 0, errors.New("البيانات غير متوافقة")
	}

	return pearsonCorrelation(x, y), nil
}

// CorrelationMatrix مصفوفة الارتباط لجميع الأعمدة الرقمية
func (df *DataFrame) CorrelationMatrix() (map[string]map[string]float64, error) {
	numericCols := make([]string, 0)
	for i, col := range df.Columns {
		if len(df.getNumericColumn(i)) > 0 {
			numericCols = append(numericCols, col)
		}
	}

	matrix := make(map[string]map[string]float64)
	for _, col1 := range numericCols {
		matrix[col1] = make(map[string]float64)
		for _, col2 := range numericCols {
			corr, _ := df.Correlation(col1, col2)
			matrix[col1][col2] = corr
		}
	}

	return matrix, nil
}

// ============================================================
// التجميع والترتيب
// ============================================================

// GroupBy تجميع البيانات حسب عمود
func (df *DataFrame) GroupBy(column string) (map[interface{}]*DataFrame, error) {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return nil, fmt.Errorf("العمود %s غير موجود", column)
	}

	groups := make(map[interface{}]*DataFrame)
	for _, row := range df.Data {
		key := row[idx]
		if _, exists := groups[key]; !exists {
			groups[key] = NewDataFrame(df.Columns)
		}
		groups[key].AddRow(row)
	}

	return groups, nil
}

// Sort ترتيب DataFrame حسب عمود
func (df *DataFrame) Sort(column string, ascending bool) error {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return fmt.Errorf("العمود %s غير موجود", column)
	}

	sort.Slice(df.Data, func(i, j int) bool {
		vi := df.Data[i][idx]
		vj := df.Data[j][idx]

		fi, oki := toFloat(vi)
		fj, okj := toFloat(vj)

		if oki && okj {
			if ascending {
				return fi < fj
			}
			return fi > fj
		}

		si := fmt.Sprintf("%v", vi)
		sj := fmt.Sprintf("%v", vj)
		
		if ascending {
			return si < sj
		}
		return si > sj
	})

	return nil
}

// ============================================================
// عمليات Join/Merge
// ============================================================

// Join دمج DataFrame آخر (Inner Join)
func (df *DataFrame) Join(other *DataFrame, leftOn, rightOn string, joinType string) (*DataFrame, error) {
	leftIdx := df.getColumnIndex(leftOn)
	rightIdx := other.getColumnIndex(rightOn)

	if leftIdx == -1 || rightIdx == -1 {
		return nil, errors.New("أعمدة الدمج غير موجودة")
	}

	// إنشاء أعمدة النتيجة
	newCols := append([]string{}, df.Columns...)
	for _, col := range other.Columns {
		if col != rightOn {
			newCols = append(newCols, col)
		}
	}

	result := NewDataFrame(newCols)

	switch joinType {
	case "inner":
		return df.innerJoin(other, leftIdx, rightIdx, newCols)
	case "left":
		return df.leftJoin(other, leftIdx, rightIdx, newCols)
	case "right":
		return df.rightJoin(other, leftIdx, rightIdx, newCols)
	case "outer":
		return df.outerJoin(other, leftIdx, rightIdx, newCols)
	default:
		return nil, errors.New("نوع Join غير معروف")
	}
}

func (df *DataFrame) innerJoin(other *DataFrame, leftIdx, rightIdx int, newCols []string) (*DataFrame, error) {
	result := NewDataFrame(newCols)
	for _, leftRow := range df.Data {
		for _, rightRow := range other.Data {
			if fmt.Sprintf("%v", leftRow[leftIdx]) == fmt.Sprintf("%v", rightRow[rightIdx]) {
				newRow := append([]interface{}{}, leftRow...)
				for i, val := range rightRow {
					if i != rightIdx {
						newRow = append(newRow, val)
					}
				}
				result.AddRow(newRow)
			}
		}
	}
	return result, nil
}

func (df *DataFrame) leftJoin(other *DataFrame, leftIdx, rightIdx int, newCols []string) (*DataFrame, error) {
	result := NewDataFrame(newCols)
	for _, leftRow := range df.Data {
		matched := false
		for _, rightRow := range other.Data {
			if fmt.Sprintf("%v", leftRow[leftIdx]) == fmt.Sprintf("%v", rightRow[rightIdx]) {
				newRow := append([]interface{}{}, leftRow...)
				for i, val := range rightRow {
					if i != rightIdx {
						newRow = append(newRow, val)
					}
				}
				result.AddRow(newRow)
				matched = true
			}
		}
		if !matched {
			newRow := append([]interface{}{}, leftRow...)
			for i := 0; i < len(other.Columns)-1; i++ {
				newRow = append(newRow, nil)
			}
			result.AddRow(newRow)
		}
	}
	return result, nil
}

func (df *DataFrame) rightJoin(other *DataFrame, leftIdx, rightIdx int, newCols []string) (*DataFrame, error) {
	return other.leftJoin(df, rightIdx, leftIdx, newCols)
}

func (df *DataFrame) outerJoin(other *DataFrame, leftIdx, rightIdx int, newCols []string) (*DataFrame, error) {
	result := NewDataFrame(newCols)
	matched := make(map[string]bool)

	for _, leftRow := range df.Data {
		hasMatch := false
		for _, rightRow := range other.Data {
			key := fmt.Sprintf("%v", rightRow[rightIdx])
			if fmt.Sprintf("%v", leftRow[leftIdx]) == key {
				newRow := append([]interface{}{}, leftRow...)
				for i, val := range rightRow {
					if i != rightIdx {
						newRow = append(newRow, val)
					}
				}
				result.AddRow(newRow)
				matched[key] = true
				hasMatch = true
			}
		}
		if !hasMatch {
			newRow := append([]interface{}{}, leftRow...)
			for i := 0; i < len(other.Columns)-1; i++ {
				newRow = append(newRow, nil)
			}
			result.AddRow(newRow)
		}
	}

	for _, rightRow := range other.Data {
		key := fmt.Sprintf("%v", rightRow[rightIdx])
		if !matched[key] {
			newRow := make([]interface{}, len(df.Columns))
			newRow[leftIdx] = rightRow[rightIdx]
			for i := 0; i < len(newRow); i++ {
				if i != leftIdx && newRow[i] == nil {
					newRow[i] = nil
				}
			}
			for i, val := range rightRow {
				if i != rightIdx {
					newRow = append(newRow, val)
				}
			}
			result.AddRow(newRow)
		}
	}

	return result, nil
}

// Concat دمج DataFrames عموديًا
func Concat(dfs ...*DataFrame) (*DataFrame, error) {
	if len(dfs) == 0 {
		return nil, errors.New("لا توجد DataFrames للدمج")
	}

	result := NewDataFrame(dfs[0].Columns)
	for _, df := range dfs {
		for _, row := range df.Data {
			result.AddRow(row)
		}
	}
	return result, nil
}

// ============================================================
// التصورات البيانية (Charts)
// ============================================================

// Chart هيكل الرسم البياني
type Chart struct {
	Type   string
	Title  string
	XLabel string
	YLabel string
	Data   map[string][]float64
	Width  int
	Height int
}

// Plot إنشاء رسم بياني
func (df *DataFrame) Plot(xCol, yCol, chartType, title string) (*Chart, error) {
	xIdx := df.getColumnIndex(xCol)
	yIdx := df.getColumnIndex(yCol)

	if xIdx == -1 || yIdx == -1 {
		return nil, errors.New("أحد الأعمدة غير موجود")
	}

	chart := &Chart{
		Type:   chartType,
		Title:  title,
		XLabel: xCol,
		YLabel: yCol,
		Data:   make(map[string][]float64),
		Width:  80,
		Height: 20,
	}

	xData := make([]float64, 0)
	yData := make([]float64, 0)

	for _, row := range df.Data {
		if x, ok := toFloat(row[xIdx]); ok {
			if y, ok := toFloat(row[yIdx]); ok {
				xData = append(xData, x)
				yData = append(yData, y)
			}
		}
	}

	chart.Data["x"] = xData
	chart.Data["y"] = yData

	return chart, nil
}

// Display عرض الرسم البياني في الترمينال
func (c *Chart) Display() {
	fmt.Printf("\n%s\n", c.Title)
	fmt.Println(strings.Repeat("=", c.Width))

	switch c.Type {
	case "line", "scatter":
		c.displayScatterLine()
	case "bar":
		c.displayBar()
	case "hist":
		c.displayHistogram()
	}
}

func (c *Chart) displayScatterLine() {
	xData := c.Data["x"]
	yData := c.Data["y"]

	if len(xData) == 0 || len(yData) == 0 {
		fmt.Println("لا توجد بيانات للعرض")
		return
	}

	minY, maxY := minMax(yData)
	yRange := maxY - minY
	if yRange == 0 {
		yRange = 1
	}

	grid := make([][]string, c.Height)
	for i := range grid {
		grid[i] = make([]string, c.Width)
		for j := range grid[i] {
			grid[i][j] = " "
		}
	}

	for i := 0; i < len(xData); i++ {
		x := int((float64(i) / float64(len(xData))) * float64(c.Width-1))
		y := c.Height - 1 - int(((yData[i]-minY)/yRange)*float64(c.Height-1))
		
		if x >= 0 && x < c.Width && y >= 0 && y < c.Height {
			if c.Type == "line" {
				grid[y][x] = "*"
			} else {
				grid[y][x] = "•"
			}
		}
	}

	fmt.Printf("%.2f ┤\n", maxY)
	for i := 0; i < c.Height; i++ {
		if i == c.Height/2 {
			fmt.Printf("      ┤ %s\n", strings.Join(grid[i], ""))
		} else {
			fmt.Printf("      ┤ %s\n", strings.Join(grid[i], ""))
		}
	}
	fmt.Printf("%.2f └", minY)
	fmt.Println(strings.Repeat("─", c.Width))
	fmt.Printf("        %s\n", c.XLabel)
}

func (c *Chart) displayBar() {
	yData := c.Data["y"]
	if len(yData) == 0 {
		fmt.Println("لا توجد بيانات للعرض")
		return
	}

	maxY := 0.0
	for _, v := range yData {
		if v > maxY {
			maxY = v
		}
	}

	for i, v := range yData {
		barLen := int((v / maxY) * float64(c.Width-10))
		fmt.Printf("%3d │ %s %.2f\n", i, strings.Repeat("█", barLen), v)
	}
}

func (c *Chart) displayHistogram() {
	data := c.Data["y"]
	if len(data) == 0 {
		fmt.Println("لا توجد بيانات للعرض")
		return
	}

	bins := 10
	minVal, maxVal := minMax(data)
	binWidth := (maxVal - minVal) / float64(bins)

	histogram := make([]int, bins)
	for _, v := range data {
		binIdx := int((v - minVal) / binWidth)
		if binIdx >= bins {
			binIdx = bins - 1
		}
		histogram[binIdx]++
	}

	maxCount := 0
	for _, count := range histogram {
		if count > maxCount {
			maxCount = count
		}
	}

	for i, count := range histogram {
		binStart := minVal + float64(i)*binWidth
		barLen := int((float64(count) / float64(maxCount)) * float64(c.Width-20))
		fmt.Printf("[%.1f-%.1f) │ %s %d\n", binStart, binStart+binWidth, strings.Repeat("█", barLen), count)
	}
}

// SaveAsJSON حفظ الرسم كـ JSON
func (c *Chart) SaveAsJSON(filepath string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath, data, 0644)
}

// ============================================================
// Machine Learning - أساسيات
// ============================================================

// LinearRegression الانحدار الخطي
type LinearRegression struct {
	Slope     float64
	Intercept float64
	RSquared  float64
}

// FitLinearRegression تدريب نموذج الانحدار الخطي
func (df *DataFrame) FitLinearRegression(xCol, yCol string) (*LinearRegression, error) {
	xIdx := df.getColumnIndex(xCol)
	yIdx := df.getColumnIndex(yCol)

	if xIdx == -1 || yIdx == -1 {
		return nil, errors.New("أحد الأعمدة غير موجود")
	}

	x := df.getNumericColumn(xIdx)
	y := df.getNumericColumn(yIdx)

	if len(x) != len(y) || len(x) == 0 {
		return nil, errors.New("البيانات غير متوافقة")
	}

	// حساب المتوسطات
	meanX := mean(x)
	meanY := mean(y)

	// حساب الميل والمقطع
	numerator := 0.0
	denominator := 0.0
	for i := range x {
		numerator += (x[i] - meanX) * (y[i] - meanY)
		denominator += (x[i] - meanX) * (x[i] - meanX)
	}

	model := &LinearRegression{}
	model.Slope = numerator / denominator
	model.Intercept = meanY - model.Slope*meanX

	// حساب R²
	ssTotal := 0.0
	ssRes := 0.0
	for i := range x {
		predicted := model.Predict(x[i])
		ssTotal += (y[i] - meanY) * (y[i] - meanY)
		ssRes += (y[i] - predicted) * (y[i] - predicted)
	}
	model.RSquared = 1 - (ssRes / ssTotal)

	return model, nil
}

// Predict التنبؤ بقيمة جديدة
func (lr *LinearRegression) Predict(x float64) float64 {
	return lr.Slope*x + lr.Intercept
}

// KMeans خوارزمية K-Means للتجميع
type KMeans struct {
	K        int
	Clusters [][]float64
	Centers  [][]float64
	MaxIter  int
}

// NewKMeans إنشاء نموذج K-Means
func NewKMeans(k, maxIter int) *KMeans {
	return &KMeans{
		K:       k,
		MaxIter: maxIter,
	}
}

// Fit تدريب نموذج K-Means
func (km *KMeans) Fit(data [][]float64) error {
	if len(data) == 0 || km.K <= 0 {
		return errors.New("بيانات غير صالحة")
	}

	n := len(data)
	dim := len(data[0])

	// تهيئة المراكز عشوائياً
	rand.Seed(time.Now().UnixNano())
	km.Centers = make([][]float64, km.K)
	for i := 0; i < km.K; i++ {
		km.Centers[i] = make([]float64, dim)
		randomIdx := rand.Intn(n)
		copy(km.Centers[i], data[randomIdx])
	}

	// التكرار
	for iter := 0; iter < km.MaxIter; iter++ {
		// تعيين كل نقطة إلى أقرب مركز
		clusters := make([][]int, km.K)
		for i, point := range data {
			minDist := math.MaxFloat64
			clusterIdx := 0
			for j, center := range km.Centers {
				dist := euclideanDistance(point, center)
				if dist < minDist {
					minDist = dist
					clusterIdx = j
				}
			}
			clusters[clusterIdx] = append(clusters[clusterIdx], i)
		}

		// تحديث المراكز
		newCenters := make([][]float64, km.K)
		for i := 0; i < km.K; i++ {
			newCenters[i] = make([]float64, dim)
			if len(clusters[i]) > 0 {
				for _, idx := range clusters[i] {
					for d := 0; d < dim; d++ {
						newCenters[i][d] += data[idx][d]
					}
				}
				for d := 0; d < dim; d++ {
					newCenters[i][d] /= float64(len(clusters[i]))
				}
			}
		}

		// التحقق من التقارب
		converged := true
		for i := 0; i < km.K; i++ {
			if euclideanDistance(km.Centers[i], newCenters[i]) > 0.0001 {
				converged = false
				break
			}
		}

		km.Centers = newCenters

		if converged {
			break
		}
	}

	return nil
}

// Predict التنبؤ بالكتلة لنقاط جديدة
func (km *KMeans) Predict(point []float64) int {
	minDist := math.MaxFloat64
	clusterIdx := 0
	for i, center := range km.Centers {
		dist := euclideanDistance(point, center)
		if dist < minDist {
			minDist = dist
			clusterIdx = i
		}
	}
	return clusterIdx
}

// NaiveBayes مصنف Naive Bayes البسيط
type NaiveBayes struct {
	Classes      []interface{}
	ClassProbs   map[interface{}]float64
	FeatureProbs map[interface{}]map[int]map[interface{}]float64
}

// NewNaiveBayes إنشاء مصنف Naive Bayes
func NewNaiveBayes() *NaiveBayes {
	return &NaiveBayes{
		Classes:      make([]interface{}, 0),
		ClassProbs:   make(map[interface{}]float64),
		FeatureProbs: make(map[interface{}]map[int]map[interface{}]float64),
	}
}

// Fit تدريب المصنف
func (nb *NaiveBayes) Fit(X [][]interface{}, y []interface{}) error {
	if len(X) != len(y) {
		return errors.New("عدد العينات لا يتطابق")
	}

	// حساب احتمالات الفئات
	classCounts := make(map[interface{}]int)
	for _, class := range y {
		classCounts[class]++
		if _, exists := nb.ClassProbs[class]; !exists {
			nb.Classes = append(nb.Classes, class)
			nb.ClassProbs[class] = 0
			nb.FeatureProbs[class] = make(map[int]map[interface{}]float64)
		}
	}

	totalSamples := float64(len(y))
	for class, count := range classCounts {
		nb.ClassProbs[class] = float64(count) / totalSamples
	}

	// حساب احتمالات الخصائص
	for featureIdx := 0; featureIdx < len(X[0]); featureIdx++ {
		for _, class := range nb.Classes {
			nb.FeatureProbs[class][featureIdx] = make(map[interface{}]float64)
		}

		for i, row := range X {
			class := y[i]
			feature := row[featureIdx]
			nb.FeatureProbs[class][featureIdx][feature]++
		}

		// تطبيع الاحتمالات
		for _, class := range nb.Classes {
			total := 0.0
			for _, count := range nb.FeatureProbs[class][featureIdx] {
				total += count
			}
			for feature := range nb.FeatureProbs[class][featureIdx] {
				nb.FeatureProbs[class][featureIdx][feature] /= total
			}
		}
	}

	return nil
}

// Predict التنبؤ بالفئة
func (nb *NaiveBayes) Predict(X []interface{}) interface{} {
	maxProb := -math.MaxFloat64
	var bestClass interface{}

	for _, class := range nb.Classes {
		prob := math.Log(nb.ClassProbs[class])

		for i, feature := range X {
			if featureProb, exists := nb.FeatureProbs[class][i][feature]; exists && featureProb > 0 {
				prob += math.Log(featureProb)
			} else {
				prob += math.Log(0.0001) // Laplace smoothing
			}
		}

		if prob > maxProb {
			maxProb = prob
			bestClass = class
		}
	}

	return bestClass
}

// DecisionTree شجرة القرار البسيطة
type DecisionTree struct {
	MaxDepth int
	MinSize  int
	Root     *TreeNode
}

type TreeNode struct {
	Feature   int
	Threshold float64
	Left      *TreeNode
	Right     *TreeNode
	Value     interface{}
	IsLeaf    bool
}

// NewDecisionTree إنشاء شجرة قرار
func NewDecisionTree(maxDepth, minSize int) *DecisionTree {
	return &DecisionTree{
		MaxDepth: maxDepth,
		MinSize:  minSize,
	}
}

// Fit تدريب شجرة القرار
func (dt *DecisionTree) Fit(X [][]float64, y []interface{}) error {
	if len(X) != len(y) {
		return errors.New("عدد العينات لا يتطابق")
	}
	dt.Root = dt.buildTree(X, y, 0)
	return nil
}

func (dt *DecisionTree) buildTree(X [][]float64, y []interface{}, depth int) *TreeNode {
	// شرط التوقف
	if depth >= dt.MaxDepth || len(X) <= dt.MinSize || dt.isPure(y) {
		return &TreeNode{
			IsLeaf: true,
			Value:  dt.mostCommon(y),
		}
	}

	// إيجاد أفضل تقسيم
	bestFeature, bestThreshold := dt.bestSplit(X, y)

	if bestFeature == -1 {
		return &TreeNode{
			IsLeaf: true,
			Value:  dt.mostCommon(y),
		}
	}

	// تقسيم البيانات
	leftX, leftY, rightX, rightY := dt.split(X, y, bestFeature, bestThreshold)

	// بناء الفروع
	return &TreeNode{
		Feature:   bestFeature,
		Threshold: bestThreshold,
		Left:      dt.buildTree(leftX, leftY, depth+1),
		Right:     dt.buildTree(rightX, rightY, depth+1),
		IsLeaf:    false,
	}
}

func (dt *DecisionTree) bestSplit(X [][]float64, y []interface{}) (int, float64) {
	bestGini := math.MaxFloat64
	bestFeature := -1
	bestThreshold := 0.0

	for feature := 0; feature < len(X[0]); feature++ {
		values := make([]float64, len(X))
		for i := range X {
			values[i] = X[i][feature]
		}
		uniqueVals := unique(values)

		for _, threshold := range uniqueVals {
			_, leftY, _, rightY := dt.split(X, y, feature, threshold)
			if len(leftY) == 0 || len(rightY) == 0 {
				continue
			}

			gini := dt.giniIndex(leftY, rightY)
			if gini < bestGini {
				bestGini = gini
				bestFeature = feature
				bestThreshold = threshold
			}
		}
	}

	return bestFeature, bestThreshold
}

func (dt *DecisionTree) split(X [][]float64, y []interface{}, feature int, threshold float64) ([][]float64, []interface{}, [][]float64, []interface{}) {
	leftX := make([][]float64, 0)
	leftY := make([]interface{}, 0)
	rightX := make([][]float64, 0)
	rightY := make([]interface{}, 0)

	for i := range X {
		if X[i][feature] < threshold {
			leftX = append(leftX, X[i])
			leftY = append(leftY, y[i])
		} else {
			rightX = append(rightX, X[i])
			rightY = append(rightY, y[i])
		}
	}

	return leftX, leftY, rightX, rightY
}

func (dt *DecisionTree) giniIndex(left, right []interface{}) float64 {
	total := float64(len(left) + len(right))
	giniLeft := 1.0
	giniRight := 1.0

	if len(left) > 0 {
		counts := make(map[interface{}]int)
		for _, v := range left {
			counts[v]++
		}
		for _, count := range counts {
			p := float64(count) / float64(len(left))
			giniLeft -= p * p
		}
	}

	if len(right) > 0 {
		counts := make(map[interface{}]int)
		for _, v := range right {
			counts[v]++
		}
		for _, count := range counts {
			p := float64(count) / float64(len(right))
			giniRight -= p * p
		}
	}

	return (float64(len(left))/total)*giniLeft + (float64(len(right))/total)*giniRight
}

func (dt *DecisionTree) isPure(y []interface{}) bool {
	if len(y) == 0 {
		return true
	}
	first := y[0]
	for _, v := range y {
		if v != first {
			return false
		}
	}
	return true
}

func (dt *DecisionTree) mostCommon(y []interface{}) interface{} {
	counts := make(map[interface{}]int)
	for _, v := range y {
		counts[v]++
	}
	maxCount := 0
	var mostCommon interface{}
	for v, count := range counts {
		if count > maxCount {
			maxCount = count
			mostCommon = v
		}
	}
	return mostCommon
}

// Predict التنبؤ
func (dt *DecisionTree) Predict(X []float64) interface{} {
	return dt.predictNode(dt.Root, X)
}

func (dt *DecisionTree) predictNode(node *TreeNode, X []float64) interface{} {
	if node.IsLeaf {
		return node.Value
	}

	if X[node.Feature] < node.Threshold {
		return dt.predictNode(node.Left, X)
	}
	return dt.predictNode(node.Right, X)
}

// ============================================================
// دوال رياضية إضافية
// ============================================================

// Normalize تطبيع البيانات (Min-Max Scaling)
func (df *DataFrame) Normalize(column string) error {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return fmt.Errorf("العمود %s غير موجود", column)
	}

	nums := df.getNumericColumn(idx)
	if len(nums) == 0 {
		return errors.New("لا توجد قيم رقمية")
	}

	minVal, maxVal := minMax(nums)
	rangeVal := maxVal - minVal

	if rangeVal == 0 {
		return errors.New("جميع القيم متساوية")
	}

	j := 0
	for i := range df.Data {
		if val, ok := toFloat(df.Data[i][idx]); ok {
			df.Data[i][idx] = (val - minVal) / rangeVal
			j++
		}
	}

	return nil
}

// Standardize توحيد البيانات (Z-score)
func (df *DataFrame) Standardize(column string) error {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return fmt.Errorf("العمود %s غير موجود", column)
	}

	nums := df.getNumericColumn(idx)
	if len(nums) == 0 {
		return errors.New("لا توجد قيم رقمية")
	}

	meanVal := mean(nums)
	stdVal := stdDev(nums)

	if stdVal == 0 {
		return errors.New("الانحراف المعياري يساوي صفر")
	}

	j := 0
	for i := range df.Data {
		if val, ok := toFloat(df.Data[i][idx]); ok {
			df.Data[i][idx] = (val - meanVal) / stdVal
			j++
		}
	}

	return nil
}

// ApplyFunction تطبيق دالة على عمود
func (df *DataFrame) ApplyFunction(column string, fn func(interface{}) interface{}) error {
	idx := df.getColumnIndex(column)
	if idx == -1 {
		return fmt.Errorf("العمود %s غير موجود", column)
	}

	for i := range df.Data {
		df.Data[i][idx] = fn(df.Data[i][idx])
	}

	return nil
}

// ============================================================
// دوال مساعدة
// ============================================================

func (df *DataFrame) getColumnIndex(column string) int {
	for i, col := range df.Columns {
		if col == column {
			return i
		}
	}
	return -1
}

func (df *DataFrame) getNumericColumn(idx int) []float64 {
	nums := make([]float64, 0)
	for _, row := range df.Data {
		if val, ok := toFloat(row[idx]); ok {
			nums = append(nums, val)
		}
	}
	return nums
}

func toFloat(val interface{}) (float64, bool) {
	switch v := val.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func percentile(sorted []float64, p float64) float64 {
	idx := p * float64(len(sorted)-1)
	lower := int(math.Floor(idx))
	upper := int(math.Ceil(idx))
	if lower == upper {
		return sorted[lower]
	}
	weight := idx - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

func pearsonCorrelation(x, y []float64) float64 {
	n := float64(len(x))
	sumX, sumY := 0.0, 0.0
	sumXY, sumX2, sumY2 := 0.0, 0.0, 0.0
	
	for i := range x {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
		sumY2 += y[i] * y[i]
	}
	
	numerator := n*sumXY - sumX*sumY
	denominator := math.Sqrt((n*sumX2 - sumX*sumX) * (n*sumY2 - sumY*sumY))
	
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

func mean(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func stdDev(data []float64) float64 {
	m := mean(data)
	variance := 0.0
	for _, v := range data {
		variance += (v - m) * (v - m)
	}
	return math.Sqrt(variance / float64(len(data)))
}

func minMax(data []float64) (float64, float64) {
	if len(data) == 0 {
		return 0, 0
	}
	min, max := data[0], data[0]
	for _, v := range data {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max
}

func euclideanDistance(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

func unique(data []float64) []float64 {
	seen := make(map[float64]bool)
	result := make([]float64, 0)
	for _, v := range data {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
