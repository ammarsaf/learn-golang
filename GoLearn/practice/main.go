package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

func challengeOne() {
	type Student struct {
		Name   string
		Scores []float64
	}

	average := func(s Student) float64 {
		total := 0.0

		for _, value := range s.Scores {
			total += value
		}

		avg := total / float64(len(s.Scores))

		return avg
	}

	type Score struct {
		Scores []float64
	}
	jack := Student{Name: "Jack", Scores: []float64{0.1, 2.4, 3.4}}
	mei := Student{Name: "mei", Scores: []float64{0.1, 2.4, 32.0}}
	raj := Student{Name: "raj", Scores: []float64{12.1, 221.4, 3.4}}

	// fmt.Println(Average(jack))
	// fmt.Println(Average(mei))
	// fmt.Println(Average(raj))

	students := []Student{jack, mei, raj}

	maxAvg := 0.0
	maxStudent := ""
	for _, s := range students {
		fmt.Printf("%s: Average = %.2f\n\n", s.Name, average(s))
		if average(s) > maxAvg {
			maxAvg = average(s)
			maxStudent = s.Name
		}
	}
	fmt.Printf("Top student %s (%.2f)\n", maxStudent, maxAvg)
}

func challengeTwo() {
	wordCount := func(text string) map[string]int {
		splittedText := strings.Split(text, " ")
		counter := make(map[string]int)

		for _, i := range splittedText {
			if _, ok := counter[i]; !ok {
				counter[i] = 0
			} else {
			}
			counter[i]++
		}
		return counter

	}

	text := "the cat sat on the mat the cat liked the mat"
	output := wordCount(text)

	fmt.Print("Output frequency:\n")
	for k, v := range output {
		fmt.Print(k, ":", v, "\n")
	}

	mostCommon := func(freq map[string]int) (string, int) {
		keyMax := ""
		valMax := 0
		for k, v := range freq {
			if v > valMax {
				keyMax = k
				valMax = v
			}
		}
		return keyMax, valMax
	}

	km, vm := mostCommon(output)
	fmt.Printf("Most common word: %s (%d times)", km, vm)
}

func challengeThree() {
	type Sale struct {
		Product string
		Region  string
		Amount  float64
	}

	totalByRegion := func(sales []Sale) map[string]float64 {

		output := make(map[string]float64)

		for _, i := range sales {
			output[i.Region] += i.Amount
		}

		return output
	}

	sales := []Sale{
		{"Laptop", "Asia", 1200.00},
		{"Phone", "Asia", 800.00},
		{"Laptop", "Europe", 1500.00},
		{"Phone", "Europe", 900.00},
		{"Laptop", "Asia", 1100.00},
		{"Phone", "Asia", 750.00},
		{"Tablet", "Europe", 600.00},
	}

	salesTot := totalByRegion(sales)
	fmt.Print("Sales by region:\n")
	for k, v := range salesTot {
		fmt.Printf("%s: %.2f\n", k, v)
	}

	totalByProduct := func(sales []Sale) map[string]float64 {

		output := make(map[string]float64)

		for _, i := range sales {
			output[i.Product] += i.Amount
		}
		return output
	}

	topProduct := func(sales []Sale) string {
		totalByProd := totalByProduct(sales)

		maxVal := 0.0
		maxProd := ""

		for k, v := range totalByProd {
			if v > maxVal {
				maxVal = v
				maxProd = k
			}
		}

		fmt.Printf("Top product: %s %.2f", maxProd, maxVal)
		return ""
	}

	fmt.Print(topProduct(sales))
}

// Goroutine
func fetchData(source string, ch chan string) {
	time.Sleep(time.Duration(rand.Intn(3)) * time.Second)
	ch <- fmt.Sprintf("Received: Data from %s: ready", source)
}
func challengeFour() {

	ch := make(chan string)

	go fetchData("Database", ch)
	go fetchData("API", ch)
	go fetchData("Filesystem", ch)
	go fetchData("Cache", ch)

	for i := 0; i < 4; i++ {
		result := <-ch
		fmt.Println(result)
	}

	testing := 3
	var test int = 4

	fmt.Print(testing, test)

}

// Listening to multiple channel
func callModel(model string, ch chan string) {
	time.Sleep(time.Duration(1+rand.Intn(5)) * time.Second)
	ch <- fmt.Sprintf("%s responded with result", model)
}
func challengeFive() {
	ch := make(chan string)
	go callModel("GPT-4", ch)
	go callModel("Gemini", ch)
	go callModel("Claude ", ch)

	select {
	case result := <-ch:
		fmt.Print(result)
	case <-time.After(3 * time.Second):
		fmt.Print("Timeout. Model took too long.")
	}

}

// API json
type Model struct {
	Name          string  `json:"name"`
	Provider      string  `json:"provider"`
	ContextWindow int     `json:"context_window"`
	PricePerToken float64 `json:"price_per_token"`
}

func ParseModel(jsonData string) ([]Model, error) {
	jsonByte := []byte(jsonData)
	var models []Model                       // instantiate models mutable models variable
	err := json.Unmarshal(jsonByte, &models) // change to dict to access, allocate value to models memory

	if err != nil {
		return nil, err
	}
	return models, err
}

func CheapestModel(models []Model) Model {

	var cheapModel Model
	cheapPrice := 0.0
	for _, model := range models {
		if cheapPrice == 0.0 {
			cheapPrice = model.PricePerToken
		}

		if model.PricePerToken < cheapPrice {
			cheapPrice = model.PricePerToken
			cheapModel = model
		}
	}
	return cheapModel
}
func challengeSix() {
	jsonStr := `[
    {"name": "GPT-4", "provider": "OpenAI", "context_window": 128000, "price_per_token": 0.03},
    {"name": "Claude", "provider": "Anthropic", "context_window": 200000, "price_per_token": 0.015},
    {"name": "Gemini", "provider": "Google", "context_window": 1000000, "price_per_token": 0.025}
]`
	output, err := ParseModel(jsonStr)
	if err != nil {
		fmt.Print(err)
	}

	for _, model := range output {
		fmt.Printf("%s %s Context - %d, Price - %.3f\n", model.Name, model.Provider,
			model.ContextWindow, model.PricePerToken)
	}

	cheapestModel := CheapestModel(output)

	fmt.Printf("Cheapest: %s at $%.3f per token",
		cheapestModel.Name,
		cheapestModel.PricePerToken)
	//prettyJSON, err := json.MarshalIndent(cheapestModel, "", "    ")
	// fmt.Println(string(prettyJSON))
}

// API server

func modelsHandler(w http.ResponseWriter, r *http.Request) {
	jsonStr := `[
    {"name": "GPT-4", "provider": "OpenAI", "context_window": 128000, "price_per_token": 0.03},
    {"name": "Claude", "provider": "Anthropic", "context_window": 200000, "price_per_token": 0.015},
    {"name": "Gemini", "provider": "Google", "context_window": 1000000, "price_per_token": 0.025}
]`
	output, err := ParseModel(jsonStr)

	modelJson, err := json.Marshal(output)

	if err != nil {
		fmt.Print(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(modelJson)

}
func challengeSeven() {
	http.HandleFunc("/models", modelsHandler)
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)

}

type BenchmarkResult struct {
	Model      string  `json:"model"`
	AvgSpeed   float64 `json:"avg_speed_ms"`
	FastestRun float64 `json:"fastest_run_ms"`
	SlowestRun float64 `json:"slowest_run_ms"`
}

type Report struct {
	Results []BenchmarkResult `json:"results"`
	Winner  string            `json:"winner"`
	Message string            `json:"message"`
}

func simulateCall(model string, ch chan float64) {
	fmt.Printf("%s is called\n", model)
	sleepTime := 100 + rand.Float64()*400
	sleepDuration := time.Duration(sleepTime) * time.Millisecond
	time.Sleep(sleepDuration)
	ch <- sleepTime
}
func benchmarkModel(model Model, runs int) BenchmarkResult {
	ch := make(chan float64)
	for range runs {
		go simulateCall(model.Name, ch)
	}

	//result := <-ch
	//fmt.Print(result)

	allSpeed := []float64{}
	for i := 0; i < runs; i++ {
		allSpeed = append(allSpeed, <-ch)
	}

	maxSpeed := allSpeed[0]
	slowSpeed := allSpeed[0]
	for _, val := range allSpeed {

		if val < maxSpeed {
			maxSpeed = val
		}
		if val > slowSpeed {
			slowSpeed = val
		}
	}
	getAvg := func(speedList []float64) float64 {
		total := 0.0
		for _, i := range speedList {
			total += i
		}
		return total / float64(len(speedList))
	}

	return BenchmarkResult{
		Model:      model.Name,
		AvgSpeed:   getAvg(allSpeed),
		FastestRun: maxSpeed,
		SlowestRun: slowSpeed,
	}
}

func runBenchmark(models []Model) Report {

	allBenchMark := []BenchmarkResult{}
	fastestSpeed := math.MaxFloat64
	fastestModel := ""

	for _, model := range models {
		result := benchmarkModel(model, 4)
		allBenchMark = append(allBenchMark, result)

		if result.AvgSpeed < fastestSpeed {
			fastestSpeed = result.AvgSpeed
			fastestModel = result.Model
		}

	}

	return Report{
		Results: allBenchMark,
		Winner:  fastestModel,
		Message: "This is the winner",
	}
}

func getAllModel() []Model {
	allModels := []Model{
		{
			Name:          "Model A",
			Provider:      "test",
			ContextWindow: 1,
			PricePerToken: 0.08,
		}, {
			Name:          "Model B",
			Provider:      "test",
			ContextWindow: 1,
			PricePerToken: 0.08,
		},
	}

	prettyJson, err := json.MarshalIndent(allModels, "", "    ")
	if err != nil {
		return nil
	}
	fmt.Print(string(prettyJson))
	return allModels
}

func doListModel(w http.ResponseWriter, r *http.Request) {
	allModel := getAllModel()
	w.Header().Set("Content-Type", "application/json")
	reportByte, err := json.Marshal(allModel)

	if err != nil {
		return
	}
	w.Write(reportByte)
}

func doBenchmark(w http.ResponseWriter, r *http.Request) {
	allModels := getAllModel()
	report := runBenchmark(allModels)
	fmt.Print("Final output\n")
	fmt.Printf("Winner: %s\n", report.Winner)
	fmt.Printf("Results: %v\n", report.Results)
	w.Header().Set("Content-Type", "application/json")
	reportByte, err := json.Marshal(report)

	if err != nil {
		return
	}

	w.Write(reportByte)
}

func challengeEight() {
	http.HandleFunc("/models", doListModel)
	http.HandleFunc("/benchmark", doBenchmark)
	fmt.Println("Server running on :8011")
	http.ListenAndServe(":8011", nil)
}

func main() {
	//challengeOne()
	// challengeTwo()
	// challengeThree()
	// challengeFour()
	// challengeFive()
	// challengeSix()
	// challengeSeven()
	challengeEight()
}
